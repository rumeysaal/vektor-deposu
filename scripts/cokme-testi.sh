#!/usr/bin/env bash
# ★ BU SCRIPT SİZİN YAZACAĞINIZ KISIMDIR.
#
# Ödev dokümanındaki T2 ve T3 senaryolarını otomatik çalıştırmalı ve her biri
# için sonucu GECTI ya da KALDI olarak basmalıdır. Örnek çıktı:
#
#   T2 (1 düğüm kill -9, 10.000 GET + 20 ASK):  GECTI
#   T3 (yük altında kill -9 ve yeniden başlatma): KALDI  (OK almış 3 id okunamadı: 4411 4412 4415)
#
# İpuçları:
#   - Kümeyi sahte-embedder ile başlatınız (EMBEDDER=sahte-embedder).
#   - Düğüm öldürmek:   docker kill -s KILL vektor-deposu-dugum-3
#     başlatmak:        docker start vektor-deposu-dugum-3
#   - Komut göndermek:  scripts/yukle.sh, scripts/sor.sh ya da doğrudan nc
#   - OK almış id'lerin listesini bir dosyada tutunuz; sonra hepsini GET ile doğrulayınız.
set -euo pipefail


# Test ayarlari
N=${1:-10000}
ILK_ID=${2:-1000000}

komut() {
    docker compose exec -T koordinator \
        bash /kod/scripts/sor.sh "$1"
}
toplu_komut() {
    docker compose exec -T koordinator \
        nc -N 127.0.0.1 7000
}
gecici=$(mktemp -d)
rapor="test-raporlari/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$rapor"
oldurulen=""

temizle() {
    if [[ -n "$oldurulen" ]]; then
        docker start "$oldurulen" >/dev/null || true
    fi
    cp -r "$gecici/." "$rapor/" || true
echo "Test raporlari: $rapor"
    rm -rf "$gecici"
}

trap temizle EXIT

dugum_sec() {
    docker compose ps --status running -q dugum |
        shuf -n 1
}
dugum_bekle() {
    local hedef=$1
    local adres cevap i

    for ((i=0; i<30; i++)); do
        adres=$(docker inspect -f \
            '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' \
            "$hedef") || return 1

        cevap=$(komut "STATS") || cevap=""

        if [[ -n "$adres" ]] &&
           printf '%s\n' "$cevap" | awk -v adres="$adres:7100" '
               $1 == "DUGUM" && $3 == adres && $4 == "CANLI" {
                   bulundu=1
               }
               END { exit !bulundu }
           '; then
            echo "Dugum kumeye tekrar katildi."
            return 0
        fi

        sleep 1
    done

    echo "HATA: Dugum kumeye donemedi."
    return 1
}
ask_sonuc() {
    local cevap
    cevap=$(komut "ASK 10 Test kaydi $1") || return 1

    printf '%s\n' "$cevap" | awk '
        NR == 1 {
            if ($1 != "RESULTS" || $2 != 10) exit 1
            next
        }
        { print }
        END { if (NR != 11) exit 1 }
    '
}

t2() {
    local id hedef i
    local hata=0

    echo "T2: Kayitlar ekleniyor..."

    {
        for ((i=0; i<N; i++)); do
            id=$((ILK_ID+i))
            printf 'ADD %s Test kaydi %s\n' "$id" "$id"
        done
        printf 'QUIT\n'
    } | toplu_komut > "$gecici/t2-add" || return 1

    if ! awk -v n="$N" '
        $0 == "OK" { ok++; next }
        $0 == "BYE" { bye++; next }
        { hata++ }
        END {
            printf "Basarili ADD: %d/%d\n", ok, n
            exit !(ok == n && bye == 1 && hata == 0)
        }
    ' "$gecici/t2-add"; then
        echo "T2: ADD hatasi"
        return 1
    fi

    for ((i=1; i<=20; i++)); do
        ask_sonuc "$i" > "$gecici/once-$i" || return 1
    done

    hedef=$(dugum_sec) || return 1
    [[ -n "$hedef" ]] || return 1

    docker kill -s KILL "$hedef" >/dev/null || return 1
    oldurulen=$hedef
    sleep 8

    {
        for ((i=0; i<N; i++)); do
            id=$((ILK_ID+i))
            printf 'GET %s\n' "$id"
        done
        printf 'QUIT\n'
    } | toplu_komut > "$gecici/t2-get" || return 1

    if ! awk -v ilk="$ILK_ID" -v n="$N" '
        NR <= n {
            id = ilk + NR - 1
            if ($0 != "TEXT Test kaydi " id) {
                printf "Okunamayan ID: %d\n", id
                hata++
            }
            next
        }
        NR == n+1 && $0 == "BYE" {
            bye=1
            next
        }
        { hata++ }
        END {
            printf "GET hata sayisi: %d\n", hata
            exit !(NR == n+1 && bye == 1 && hata == 0)
        }
    ' "$gecici/t2-get"; then
        hata=$((hata+1))
    fi

    for ((i=1; i<=20; i++)); do
        if ! ask_sonuc "$i" > "$gecici/sonra-$i" ||
           ! cmp -s "$gecici/once-$i" "$gecici/sonra-$i"; then
            echo "ASK sonucu farkli: $i"
            hata=$((hata+1))
        fi
    done

    docker start "$hedef" >/dev/null || return 1
    oldurulen=""

    dugum_bekle "$hedef" || return 1

    [[ "$hata" -eq 0 ]]
}
    

t3() {
    local id hedef i j
    local hata=0
    local baslangic=$((ILK_ID+N))
    local es=4
    local pid
    local aktif
    local -a pidler=()

    hedef=$(dugum_sec) || return 1
    [[ -n "$hedef" ]] || return 1

    : > "$gecici/ok-idler"

    echo "T3: Eszamanli ADD yuku baslatiliyor..."

    for ((j=0; j<es; j++)); do
        (
            {
                for ((i=j; i<N; i+=es)); do
                    id=$((baslangic+i))
                    printf 'ADD %s Test kaydi %s\n' "$id" "$id"
                    sleep 0.1
                done
                printf 'QUIT\n'
            } | toplu_komut > "$gecici/t3-add-$j"
        ) &

        pidler+=("$!")
    done

    sleep 1

    aktif=0

    for pid in "${pidler[@]}"; do
        if kill -0 "$pid" 2>/dev/null; then
            aktif=1
        fi
    done

    if [[ "$aktif" -eq 0 ]]; then
        echo "Yuk cok erken bitti."
        return 1
    fi

    echo "T3: Dugum olduruluyor..."

    docker kill -s KILL "$hedef" >/dev/null || return 1
    oldurulen=$hedef

    sleep 8

    docker start "$hedef" >/dev/null || return 1
    oldurulen=""

    for pid in "${pidler[@]}"; do
        wait "$pid" || hata=1
    done

    dugum_bekle "$hedef" || return 1

    for ((j=0; j<es; j++)); do
        awk -v ilk="$baslangic" -v j="$j" -v es="$es" -v n="$N" '
            $0 == "BYE" { bye++; next }
            {
                i = j + (NR-1)*es
                if (i >= n) {
                    hata=1
                    next
                }
                if ($0 == "OK")
                    printf "%d\n", ilk+i
                else if ($0 !~ /^ERROR/)
                    hata=1
            }
            END {
                beklenen = int((n+es-1-j)/es)
                exit !(NR == beklenen+1 && bye == 1 && hata == 0)
            }
        ' "$gecici/t3-add-$j" >> "$gecici/ok-idler" || hata=1
    done

    [[ "$hata" -eq 0 ]] || return 1
    [[ -s "$gecici/ok-idler" ]] || return 1

    echo "Basarili ADD sayisi: $(wc -l < "$gecici/ok-idler")"

    {
        while read -r id; do
            printf 'GET %s\n' "$id"
        done < "$gecici/ok-idler"

        printf 'QUIT\n'
    } | toplu_komut > "$gecici/t3-get" || return 1

    awk '
        NR == FNR {
            idler[FNR]=$1
            n=FNR
            next
        }
        FNR <= n {
            if ($0 != "TEXT Test kaydi " idler[FNR]) {
                printf "Okunamayan ID: %s\n", idler[FNR]
                hata++
            }
            next
        }
        FNR == n+1 && $0 == "BYE" {
            bye=1
            next
        }
        { hata++ }
        END {
            printf "GET hata sayisi: %d\n", hata
            exit !(FNR == n+1 && bye == 1 && hata == 0)
        }
    ' "$gecici/ok-idler" "$gecici/t3-get"
}
sonuc=0

if t2; then
    echo "T2: GECTI"
else
    echo "T2: KALDI"
    sonuc=1
fi

if [[ -n "$oldurulen" ]]; then
    docker start "$oldurulen" >/dev/null || exit 1
    dugum_bekle "$oldurulen" || exit 1
    oldurulen=""
fi

if t3; then
    echo "T3: GECTI"
else
    echo "T3: KALDI"
    sonuc=1
fi

