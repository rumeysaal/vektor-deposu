# Dağıtık Vektör Deposu — Şablon

Sistem Programlama 2026–2027 dönem ödevinin şablon reposudur. Ödevin bütün
ayrıntıları (mimari, görevler, testler, puanlama, takvim) ödev metninde
anlatılmaktadır. Bu dosyada yalnızca şablonun nasıl çalıştırıldığı yer almaktadır.

### 📄 [Ödev metni için tıklayınız](odev/ODEV-METNI.md)

- [Ödevin akışı: bir cümle sisteme nasıl girer, bir soru nasıl cevaplanır?](odev/ODEV-AKISI.md)
- [Uygulama: ödevdeki sistem çağrılarının C ve Go örnekleri](uygulama/README.md)

Şablon ilk günden uçtan uca çalışmaktadır: küme kurulmakta, masallar yüklenmekte,
sorular anlamca aranmakta ve dil modeli cevap üretmektedir. Ancak kayıtlar yalnızca
bellekte ve tek kopya tutulmaktadır; bir düğüm `kill -9` ile öldürüldüğünde kayıtlar
kaybolmaktadır. Bu eksikleri gidermek sizin görevinizdir.

## Repo nasıl kullanılmalıdır?

- Bu repo, grubun **yalnızca bir üyesi** tarafından fork'lanmalıdır (sağ üstteki
  **Fork** düğmesi). Diğer üyeler bu fork'a collaborator olarak eklenmeli
  (Settings → Collaborators) ve bütün grup aynı fork üzerinde çalışmalıdır.
- Biten ödev, fork'un `main` dalına **push** edilmeli ya da dallardan pull request
  açılarak fork'un içinde **merge** edilmelidir. Şablon repoya
  (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına konan `v1.0` etiketiyle, en geç **3 Ocak 2027 Pazar 23.59**
  yapılmaktadır (ayrıntılar: [ödev metni, 11.1](odev/ODEV-METNI.md#111-teslim)).
- 3 ve 4 kişilik gruplar için önerilen iş bölümü ve haftalık plan
  [ödev metninin 10. bölümünde](odev/ODEV-METNI.md#10-çalışma-takvimi-ve-iş-bölümü) verilmektedir.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
# ... çalışma ...
git push origin main
git tag v1.0 && git push origin v1.0      # teslim
```

## İçindekiler

| Bileşen | Dosya | Durum |
|---|---|---|
| Küme üyeliği: katılım, kalp atışı, CANLI/OLU | `koordinator/kume.go`, `dugum/uyelik.go` | hazır |
| gRPC arayüzü ve üretilmiş kodu | `proto/kume.proto`, `kumepb/` | hazır |
| Düğümler arası mesaj (Selam) | `dugum/sunucu.go`, `dugum/uyelik.go` | hazır |
| İstemci protokolü (ADD, GET, ASK, ANSWER, STATS, QUIT) | `koordinator/protokol.go`, `koordinator/sunucu.go` | hazır |
| Embedding modeli (çocuk process, pipe) | `koordinator/embedder.go`, `cmd/sahte-embedder` | hazır |
| Dil modeli ile cevap üretme | `koordinator/uretici.go` | hazır |
| Tek komutla çalıştırma | `docker-compose.yml`, `Dockerfile`, `.env` | hazır |
| Ölçüm ve test araçları (`yuk`, `onbellek`, `strace-dugum.sh`) | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | hazır |
| **Görev A:** sistem çağrılarıyla diske yazma | `dugum/disk.go` | **★ sizin** |
| **Görev B:** shard koordinasyonu, katalog | `koordinator/yerlesim.go` | **★ sizin** |
| Çökme testi scripti | `scripts/cokme-testi.sh` | **★ sizin** |
| Geçici yerine-koyucular | `dugum/bellek.go`, `koordinator/basit_yerlesim.go` | hazır, sonra kullanılmayacak |

## 1. Gereksinimler

- Docker Desktop (Windows, macOS) ya da Docker Engine (Linux)
- `go-baslangic` reposundaki ortam. İmajlar ilk çalıştırmada kendiliğinden
  indirilmektedir (toplam ~2,5 GB, bir kez).
- Docker Desktop'ta en az 4 GB bellek ayrılmış olmalıdır (Settings → Resources).

## 2. Tek komutla çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

1 koordinatör (gerçek embedding modeliyle), 5 depolama düğümü ve dil modeli
başlamaktadır. Düğümler kendiliğinden kümeye katılmakta ve birbirlerine selam
göndermektedir. Durdurmak için Ctrl+C'ye basınız.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

## 3. Masalınızı yükleme ve soru sorma

Grubunuza verilen `grup-NN.txt` dosyasını `veri/` klasörüne kopyalayınız. Sonra:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt
docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Masalınız gelene kadar `veri/ornek-masal.txt` dosyası kullanılabilir; örnek
sorular ve beklenen cevaplar `veri/ornek-sorular.txt` dosyasındadır.
Bütün soruları tek seferde sormak ve beklenen cevabın bulunup bulunmadığını görmek için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt          # yalnızca ASK
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt  # ANSWER da (yavaş)
```

Hazır `BellekDepo` ile 25 sorunun 21'inde doğru cümle ilk 5 sonuç içinde gelmektedir. Kendi
kodunuzla da aynı sonuç alınmalıdır. Kendi masalınız için aynı biçimde (`soru<TAB>beklenen`)
bir soru dosyası yazabilirsiniz.

Komutları elle yazmak için koordinatöre bağlanınız:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding modelinin metinleri nasıl sayılara çevirdiğini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyle oynama

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü `kill -9` ile öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü yeniden başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| 3. düğümün sistem çağrılarını izlemek | `docker compose exec --index 3 dugum sh -c 'strace -f -p $(pidof dugum)'` |
| 3. düğümün veri klasörüne bakmak | `docker compose exec --index 3 dugum ls -l /veri/dugum-3` |
| Kümeyi durdurmak (veriler kalır) | `docker compose down` |
| Kümeyi verileriyle birlikte silmek | `docker compose down -v` |

### 4.1 Ölçüm araçları

Ölçümler (ödev metni, bölüm 8) için şu araçlar hazır verilmektedir. Yük ölçümlerinde
`.env` dosyasında `EMBEDDER=sahte-embedder` kullanınız; gerçek model cümle başına 30–100 ms
harcadığı için sizin kodunuzun süresini gölgelemektedir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD gönderip saniyedeki ADD sayısını ve gecikmeyi ölçmek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK gönderip gecikme dağılımını ölçmek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Bir düğümün sistem çağrılarını bir komut süresince saymak | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Bir dosyanın yüzde kaçının sayfa önbelleğinde olduğunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir dosyayı önbellekten atmak (soğuk önbellek; root gerekmez) | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir komutun süresini, CPU zamanını ve page fault sayılarını görmek | `/usr/bin/time -v <komut>` | M1, M5 |

- `yuk ekle` her seferinde aynı cümleleri üretmektedir (`-tohum`); id'ler `-ilk` ile verilmektedir. Aynı id ikinci kez gönderilirse `ERROR VAR` alınmaktadır.
- `yuk` bilgisayarınızdan da çalıştırılabilmektedir: `go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100`.
- `onbellek bosalt`, `posix_fadvise(POSIX_FADV_DONTNEED)` ile yalnızca verilen dosyanın sayfalarını atmaktadır; `echo 3 > /proc/sys/vm/drop_caches` gibi bütün sistemi etkilememekte ve Docker Desktop'ta da çalışmaktadır. Ardından `onbellek durum` ile %0'a indiği doğrulanmalıdır.
- `strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılmaktadır. R=2 ve 5 düğümde her kayıt yalnızca 2 düğüme gittiği için seçilen düğüm isteklerin bir kısmını görmektedir.

## 5. Ayarlar

`.env` (docker compose kendiliğinden okumaktadır):

| Değişken | Değerler |
|---|---|
| `DUGUM_SAYISI` | düğüm sayısı (varsayılan 5) |
| `DEPO` | `bellek` (hazır) · `disk` (Görev A) |
| `EMBEDDER` | `model-embedder` (gerçek model) · `sahte-embedder` (testler, hızlı ve deterministik) |

`kume.conf` (koordinatör):

| Değişken | Değerler |
|---|---|
| `KOPYA` | her kaydın kaç düğümde saklanacağı, R (varsayılan 2) |
| `YERLESIM` | `basit` (hazır) · `shard` (Görev B) |

Ayar değiştirildikten sonra `docker compose up --build -d` komutunu tekrar çalıştırınız.

## 6. Geliştirme döngüsü

Kodu değiştirdikten sonra yalnızca şu komut yeterlidir; değişen imajlar yeniden
derlenmekte ve değişen konteynerler yeniden başlatılmaktadır:

```bash
docker compose up --build -d
```

Docker Compose olmadan, process'ler hâlinde (strace ve `kill -9` denemeleri için
en kolay yol) `go-baslangic` ortamının içinde:

```bash
bash scripts/yerel-kume.sh 3 disk        # 1 koordinatör + 3 düğüm, sahte-embedder ile
kill -9 $(cat veri/log/dugum-2.pid)
strace -f -e trace=write,fsync -p $(cat veri/log/dugum-1.pid)
bash scripts/yerel-kume.sh durdur
```

## 7. Grupta çok makineli çalıştırma

Gruplar 3–4 kişiden oluşmaktadır; sistem en az iki makinede çalıştırılmaktadır.
Makineler iki türe ayrılmaktadır:

| Makine | Sayı | Çalışan | Script |
|---|---|---|---|
| Dil modeli makinesi | 1 | llama.cpp sunucusu (port 8081) | `scripts/dil-modeli.sh` |
| Küme makineleri | en az 1 | koordinatör (yalnızca birinde, port 7000/7001) ve düğümler (port 7101–7109) | `scripts/kume-makinesi.sh` |

**Her grup dil modelini kendi bilgisayarlarından birinde çalıştırmaktadır;** bölüm
tarafından ortak bir dil modeli sunucusu verilmemektedir. Ekran kartı
gerekmemektedir: Qwen3.5-4B (`orta`) yalnızca işlemciyle de çalışmaktadır (dizüstü
bir işlemcide bir cevap yaklaşık 10–30 saniye). **Dil modeli makinesi olarak belleği
en fazla olan (en az 8 GB) bilgisayarı seçiniz.** Grupta NVIDIA ekran kartlı bir
bilgisayar varsa o seçilip 9B modeli (`buyuk --gpu`) kullanılabilmektedir. Grup
sayısına göre dağılım şöyledir:

| Grup | Dil modeli makinesi | Küme makineleri |
|---|---|---|
| 3 kişi | A | B: koordinatör ve düğümler; C: düğümler |
| 4 kişi | A | B: koordinatör ve düğümler; C ve D: düğümler |

Dil modeli makinesi de isterse düğüm çalıştırabilmektedir (düğümler az bellek
kullanmaktadır). Bütün makineler aynı ağda olmalı ve güvenlik duvarı ilgili
portlara izin vermelidir.

### 7.1 Dil modeli makinesi

```bash
bash scripts/dil-modeli.sh kucuk         # Qwen3.5-0.8B, indirme yok, ~1,5 GB RAM
bash scripts/dil-modeli.sh orta          # Qwen3.5-4B, ~3 GB bir kez indirilir, ~4 GB RAM (önerilen)
bash scripts/dil-modeli.sh buyuk --gpu   # Qwen3.5-9B, ~5,7 GB, NVIDIA ekran kartıyla
```

Script modeli indirmekte (SHA-256 ile doğrulamaktadır), sunucuyu başlatmakta,
bir deneme sorusu göndermekte ve koordinatör makinesinde çalıştırılacak komutu
basmaktadır. Sunucu arka planda çalışmaya devam etmektedir:

```bash
bash scripts/dil-modeli.sh dene          # bir soru gönderip süresini ölçer
docker logs -f vektor-dil-modeli         # günlükler
bash scripts/dil-modeli.sh durdur
```

### 7.2 Küme makineleri

Koordinatör makinesinde (dil modeli 10.0.0.7'de çalışıyorsa):

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Her düğüm **ayrı bir terminalde** başlatılmaktadır; koordinatör makinesi de
düğüm çalıştırabilmektedir. Koordinatörün IP'si 10.0.0.5 ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1     # 1. terminal
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2     # 2. terminal
```

Düğümün adı makinenin IP'sinin son sayısından ve düğüm numarasından
oluşmaktadır: 10.0.0.12 makinesindeki 2. düğüm `dugum-122` adını almakta ve
7102 portunu dinlemektedir. Aynı komut tekrar çalıştırıldığında düğüm aynı
kimlikle ve aynı veri klasörüyle kümeye geri dönmektedir.

| Amaç | Komut |
|---|---|
| Düğümü `kill -9` ile öldürmek | `docker kill -s KILL dugum-122` |
| Düğümü düzgünce durdurmak | düğümün terminalinde Ctrl+C |
| Düğümün sistem çağrılarını izlemek | `docker exec dugum-122 sh -c 'strace -f -p $(pidof dugum)'` |
| Bu makinedeki kümeyi durdurmak | `bash scripts/kume-makinesi.sh durdur` |

Depo türü `.env` dosyasındaki `DEPO` değişkeninden alınmaktadır. IP
kendiliğinden bulunamazsa (Windows/WSL'de) `ipconfig` ile bakılan adres
verilmelidir:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme yaparken (dil modeli makinesine erişim yokken) koordinatör
`yok` ile başlatılabilmektedir; o durumda ANSWER dışındaki bütün komutlar
çalışmaktadır:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` değiştirilirse `kumepb/` yeniden üretilmelidir. `protoc`,
`protoc-gen-go` ve `protoc-gen-go-grpc` kurulu bir ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

Değişikliğin gerekçesi README'nize yazılmalıdır.

## 9. DiskDepo tasarım kararları (Görev A)

- **Kalıcı kayıt:** Metin ve CRC başlığı yazılıp `fsync` yapılır; ardından vektör yazılıp `fsync` yapılır. Ancak iki işlem de tamamlandığında id, bellek içindeki indekse eklenir. Yinelenen id yeniden yazılmaz.
- **Kurtarma:** Metin ve vektör dosyalarının aynı sıradaki id'leri karşılaştırılır. CRC'si geçerli metin ve tam vektör içeren ortak başlangıç korunur; yarım ya da eşleşmeyen kuyruk her iki dosyadan `ftruncate` ile kesilir. İndeks yalnızca bu ortak kayıtlardan kurulur. Böylece vektör yazılmadan önce çöken bir kayıt sonraki açılışta yeniden eklenebilir.
- **mmap büyütme ve eşzamanlılık:** Açılışta vektör dosyasının geçerli kısmı eşlenir. Her arama, kısa süreli kilit altında o anda onaylanmış dosya boyutu için kendisine ait salt okunur `MAP_SHARED` eşlemesini alır. Açılıştaki eşleme boyutu uygunsa ilk arama onu kullanır. Dosya uzadığında sonraki arama yeni boyutu eşler; devam eden aramanın bölgesi değiştirilmez. Tarama sırasında yazma kilidi tutulmadığından `Kaydet` sona kayıt ekleyebilir. Arama bittiğinde kendi eşlemesini `munmap` ile bırakır.
- **T5 verisi:** `cmd/t5-yukle`, tek düğüm için doğrudan dosya biçimlerine uygun bir milyon kayıt üretebilir. Bu kayıtlar koordinatör kataloğuna eklenmediğinden T5 için ayrı tek düğümlü test ortamı gerekir (örneğin hazır basit yerleşimle). T5 süreleri ve M1 ölçümleri gerçek testler gerçekleştirildikten sonra rapora eklenmelidir.

Entegrasyon dalında disk deposu ve shard yerleşimi varsayılan olarak etkindir. Test ve ölçüm sonuçları henüz doğrulanmamıştır.
## 10. Kabul testleri

### Test ortamı

- İşletim sistemi: Windows, Docker Desktop ve WSL2
- İşlemci: AMD Ryzen 3 3200U
- Çekirdek sayısı: 2 fiziksel, 4 mantıksal
- Fiziksel bellek: 4 GB RAM
- Docker ortamı: 4 mantıksal CPU, yaklaşık 1,59 GiB bellek
- Depo türü: disk
- Yerleşim: shard
- Embedder: sahte-embedder
- Düğüm sayısı: 5
- Kopya sayısı: R=2

### T1 — Kayıt ekleme ve dengeli dağılım

10.000 ADD isteğinin tamamı başarılı olmuştur.

| Düğüm | Kayıt sayısı |
|---|---:|
| 1 | 4024 |
| 2 | 4023 |
| 3 | 3984 |
| 4 | 3984 |
| 5 | 3985 |
| Toplam | 20000 |

Benzersiz kayıt sayısı 10000, düğüm başına ortalama kayıt sayısı 4000'dir. Bütün düğümler 3200–4800 kabul aralığındadır.

- Toplam süre: 245,25 saniye
- Yazma hızı: 40,8 ADD/sn
- Ortalama gecikme: 24,52 ms

**Sonuç: GEÇTİ.**

### T2 — Düğüm çökmesi

Ayrı bir temiz test kümesine 10000 kayıt eklenmiş ve rastgele seçilen bir düğüm SIGKILL ile durdurulmuştur.

- Başarılı ADD: 10000/10000
- GET hata sayısı: 0
- Eşleşen ASK sonuçları: 20/20
- Düğümün kümeye yeniden katılması: Başarılı

**Sonuç: Çökme testi GEÇTİ.**

Not: T2, T1 ile aynı veri kümesi üzerinde değil, ayrı bir temiz kümede gerçekleştirilmiştir.

### T3 — Yazma sırasında düğüm çökmesi

Dört eşzamanlı bağlantı üzerinden ADD yükü oluşturulurken rastgele bir düğüm durdurulmuş ve yeniden başlatılmıştır.

- Başarılı ADD: 10000
- GET hata sayısı: 0
- Düğümün kümeye yeniden katılması: Başarılı
- Test sonundaki benzersiz kayıt sayısı: 20000
- Toplam fiziksel kayıt sayısı: 40000

Disk dosyalarının boyutlarının düğümlerdeki kayıt sayılarıyla tutarlı olduğu görülmüştür. Ayrıntılı CRC ve disk içeriği doğrulaması yapılmamıştır.

**Sonuç: Çökme testi GEÇTİ.**

T2 ve T3 test komutu:

```bash
bash scripts/cokme-testi.sh 10000 1000000
```

Ham test çıktıları: [T2 ve T3 raporları](test-raporlari/20261227-164014/)

### T4 — Koordinatör çökmesi

5000 kayıt eklendikten sonra koordinatör SIGKILL ile durdurulmuş ve yeniden başlatılmıştır.

- Başarılı ADD: 5000/5000
- Yeniden başlatma sonrası kayıt sayısı: 5000
- Başarılı GET: 5000/5000
- GET hata sayısı: 0
- Yeni kayıt ekleme ve okuma: Başarılı

**Sonuç: GEÇTİ.**

### T5 ve T6

Test sonuçları tamamlandığında eklenecektir.

## 11. Performans ölçümleri

### M3 — Sistem çağrılarının ölçülmesi

Ölçümler tek düğümlü, R=1, disk depolu ve sahte-embedder kullanılan bir test kümesinde `strace -c -f` ile gerçekleştirilmiştir. Her ölçüm üç kez tekrarlanmıştır.

#### Kaydet ölçümü

Her tekrarda 1000 ADD isteği, tek eşzamanlı bağlantı üzerinden gönderilmiştir.

```bash
bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1 -ilk 1000000 -tohum 1
bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1 -ilk 2000000 -tohum 1
bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1 -ilk 3000000 -tohum 1
```

| Ölçüm | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama |
|---|---:|---:|---:|---:|
| Süre (sn) | 25.03 | 19.62 | 18.05 | 20.90 |
| ADD/sn | 39.9 | 51.0 | 55.4 | 48.77 |
| Gecikme (ms) | 25.02 | 19.60 | 18.03 | 20.88 |
| Sistem çağrısı | 70213 | 67817 | 67585 | 68538.33 |
| fsync | 2000 | 2000 | 2000 | 2000 |
| pwrite64 | 2000 | 2000 | 2000 | 2000 |
| fsync süresi (sn) | 3.798 | 3.259 | 3.250 | 3.436 |

Toplam 3000 ADD isteğinin tamamı başarılı olmuştur. Her kayıt başına iki `pwrite64` ve iki `fsync` çağrısı gözlemlenmiştir. Bu sonuç metin ve vektör dosyalarının ayrı ayrı yazılması ve senkronize edilmesiyle uyumludur.

Tekrarlar arasında depo temizlenmemiştir. Bu nedenle veri miktarı artmış ve başlangıç koşulları değişmiştir.

Ham çıktılar: [Tekrar 1](m3-kaydet-1.txt), [Tekrar 2](m3-kaydet-2.txt), [Tekrar 3](m3-kaydet-3.txt).

#### Ara ölçümü

3001 kayıt içeren aynı depo üzerinde her tekrarda 100 ASK 10 isteği gönderilmiştir.

Aşağıdaki komut üç kez çalıştırılmıştır:

```bash
bash scripts/strace-dugum.sh 1 yuk sor -n 100 -k 10 -es 1 -tohum 2
```

| Ölçüm | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama |
|---|---:|---:|---:|---:|
| Süre (sn) | 1.51 | 2.19 | 1.73 | 1.81 |
| ASK/sn | 66.4 | 45.6 | 57.7 | 56.57 |
| Gecikme (ms) | 14.99 | 21.88 | 17.17 | 18.01 |
| Sistem çağrısı | 5419 | 5834 | 6103 | 5785.33 |
| mmap | 100 | 100 | 100 | 100 |
| munmap | 100 | 100 | 100 | 100 |
| pread64 | 1002 | 1003 | 1002 | 1002.33 |
| fsync | 0 | 0 | 0 | 0 |

Toplam 300 ASK isteğinin tamamına düğüm cevap vermiştir. Her arama için bir `mmap` ve bir `munmap` çağrısı gözlemlenmiştir. Arama sırasında `fsync` çağrısı gerçekleşmemiştir.

Ham çıktılar: [Tekrar 1](m3-ara-1.txt), [Tekrar 2](m3-ara-2.txt), [Tekrar 3](m3-ara-3.txt).

#### Değerlendirme

Kaydet işlemlerinde kalıcı disk yazma ve senkronizasyon çağrıları, Ara işlemlerinde ise bellek eşleme çağrıları gözlemlenmiştir. Her iki işlemde de sistem çağrısı sürelerinin en büyük kısmını `futex` oluşturmuştur.

Strace tarafından raporlanan sistem çağrısı süreleri iş parçacıkları üzerinden toplandığından gerçek çalışma süresinden yüksek olabilmektedir. Sistem çağrısı hata sayıları doğrudan başarısız istemci isteği sayısı olarak değerlendirilmemelidir.

M3 ölçümleri tamamlanmıştır. M1 ve M2 ölçümleri ilgili sonuçlar elde edildiğinde eklenecektir.