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
oldurulen=""

temizle() {
    if [[ -n "$oldurulen" ]]; then
        docker start "$oldurulen" >/dev/null || true
    fi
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
    local id cevap hedef i
    local hata=0
    local yuk_pid
    local baslangic=$((ILK_ID+N))

    hedef=$(dugum_sec) || return 1
    [[ -n "$hedef" ]] || return 1

    : > "$gecici/ok-idler"

    echo "T3: ADD yuku baslatiliyor..."

    (
        for ((i=0; i<N; i++)); do
            id=$((baslangic+i))
            cevap=$(komut "ADD $id Test kaydi $id") || cevap="HATA"

            if [[ "$cevap" == "OK" ]]; then
                echo "$id" >> "$gecici/ok-idler"
            fi
        done
    ) &

    yuk_pid=$!

    sleep 2

    if ! kill -0 "$yuk_pid" 2>/dev/null; then
        wait "$yuk_pid" || true
        echo "Yuk cok erken bitti."
        return 1
    fi

    docker kill -s KILL "$hedef" >/dev/null || return 1
    oldurulen=$hedef
    sleep 8

    docker start "$hedef" >/dev/null || return 1
    oldurulen=""

    wait "$yuk_pid" || return 1
    dugum_bekle "$hedef" || return 1

    [[ -s "$gecici/ok-idler" ]] || return 1

    while read -r id; do
        cevap=$(komut "GET $id") || cevap="HATA"

        if [[ "$cevap" != "TEXT Test kaydi $id" ]]; then
            echo "Okunamayan ID: $id"
            hata=$((hata+1))
        fi
    done < "$gecici/ok-idler"

    [[ "$hata" -eq 0 ]]
}

if t2; then
    echo "T2: GECTI"
else
    echo "T2: KALDI"
fi

if [[ -n "$oldurulen" ]]; then
    docker start "$oldurulen" >/dev/null
    oldurulen=""
    sleep 8
fi

if t3; then
    echo "T3: GECTI"
else
    echo "T3: KALDI"
fi

