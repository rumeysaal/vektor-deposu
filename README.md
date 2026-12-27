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
- **T5 verisi:** `cmd/t5-yukle`, tek düğüm için doğrudan dosya biçimlerine uygun bir milyon kayıt üretebilir. Doğrudan üretilen kayıtların koordinatör kataloğuna da tanıtılması gerekir. Tek düğümlü deneyde shard yerleşimi ve KOPYA=1 kullanılarak katalog bu kayıtlara uygun hazırlanmıştır.

Birleşik sürümde disk deposu ve shard yerleşimi varsayılan olarak etkindir. Test ve ölçüm sonuçları aşağıdadır.

### 9.1 Shard koordinasyonu tasarım kararları (Görev B)

**Geliştirici: Esma Sultan Uslu.** Kaynak dosya: [koordinator/yerlesim.go](koordinator/yerlesim.go).

#### Shard sayısı ve eşleme

Sistemde 256 mantıksal shard kullanılır (`shardSayisi = 256`). Her kaydın shard numarası `id % 256` işlemiyle deterministik olarak hesaplanır. Sabit shard sayısı, fiziksel düğüm sayısından bağımsız bir mantıksal bölümleme ve basit, tekrar hesaplanabilir bir eşleme sağlar. 256 sayısı bir tasarım tercihidir; farklı shard sayılarıyla karşılaştırmalı optimizasyon ölçümü yapılmamıştır.

#### Düğüm atama stratejisi

`adayDugumler()` fonksiyonu canlı düğümleri ID değerlerine göre sıralar. Başlangıç konumu, shard numarasının canlı düğüm sayısına göre modu alınarak belirlenir. Kayıt için bu konumdan itibaren döngüsel olarak R farklı düğüm seçilir ve `Kaydet` istekleri paralel gönderilir (her RPC için 3 saniye zaman aşımı).

Örneğin beş canlı düğüm (ID 1–5) ve R=2 durumunda shard 0 için öncelikli düğümler 1 ve 2, shard 1 için 2 ve 3, shard 4 için 5 ve 1'dir. Başarısız yazımda sıradaki aday denenir; yeterli onay yoksa `ErrYetersizKopya` döndürülür.

Küme üyeliği değişirse yeni kayıtlar güncel canlı düğüm listesine göre yerleştirilir. Eski kayıtların gerçek kopya konumları ID bazındaki katalogda korunur. `shardHaritasi` her shard için son kaydedilen düğüm listesini tutar; üyelik değişimi veya yedek aday kullanımı nedeniyle bir shard içindeki bütün kayıtların aynı düğümlerde olması garanti edilmez. Okuma için esas kaynak ID bazındaki katalogdur. Mevcut kayıtların otomatik yeniden dağıtılması veya kayıp kopyaların otomatik tamamlanması uygulanmamıştır.

#### Kalıcı katalog ve koordinatör kurtarma

`katalog.log` dosyasında her kayıt, shard numarası, kayıt ID'si ve başarılı yazma onayı alınan düğümlerin ID'lerini içeren bir JSON satırı olarak tutulur. Örnek:

```json
{"shard":0,"id":256,"dugumler":[1,2]}
```

R farklı düğümden yazma onayı geldikten sonra `katalogaEkleVeFsync()` ile kayıt dosyanın sonuna eklenir ve `fsync` (`os.File.Sync()`) başarılı olduktan sonra bellek içindeki katalog güncellenir. Böylece başarılı ADD yanıtı katalog yazımı tamamlandıktan sonra verilir. Koordinatör yeniden başladığında `katalogYukle()` dosyadan geçerli JSON satırlarını okuyarak katalog ve shard haritasını yeniden kurar. Katalogda bulunmayan ID'ler GET ve ASK sonuçlarında gösterilmez.

#### Eşzamanlılık ve sorgulama

Aynı ID'ye yapılan eşzamanlı ADD işlemleri ID bazlı mutex ile sıralanır; katalogdaki bir ID için `ErrVar` döndürülür. Katalog erişimlerinde `sync.RWMutex` kullanılır.

GET işleminde katalogdaki canlı kopyalar öncelikli olmak üzere düğümler sırayla denenir (her RPC için 1 saniye zaman aşımı). ASK işleminde scatter-gather yaklaşımıyla bütün canlı düğümlere paralel sorgu gönderilir (her RPC için 2 saniye zaman aşımı). Gelen sonuçlar birleştirilir, aynı ID'nin kopyaları tekilleştirilir, katalogda bulunmayan kayıtlar elenir ve birleştirilmiş sonuçlar arasından en iyi k tanesi döndürülür.

#### Yük dengesi doğrulaması

T6 grup provasında R=2, 5 düğüm ve 10.000 ADD ile toplam 20.000 fiziksel kopya oluşturulmuştur. Düğüm başına beklenen ortalama 4.000 kayıttır. Ölçülen dağılım 4.024, 4.023, 3.984, 3.984 ve 3.985 kayıttır. En büyük mutlak sapma %0,60'tır; bütün düğümler ödevdeki ±%20 kabul sınırını sağlamaktadır. Ayrıntılı sonuçlar T1 ve T6 bölümlerinde, gecikme ölçümleri M4 bölümünde verilmiştir.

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

### T5 — Tek düğümde 1.000.000 vektörle arama (27 Aralık 2026)

Ölçüm: Semiha Karanfil; M2 ile aynı WSL2 ortamında, Docker kullanılmadan. Disk deposu, shard yerleşimi, `KOPYA=1`, sahte-embedder ve tek düğüm kullanıldı. Gerçek dil modeli çalıştırılmadı.

Bir milyon kayıt doğrudan `cmd/t5-yukle` ile üretildi. `ls -lh` çıktısında `metin.dat` yaklaşık 30 MB ve `vektor.dat` yaklaşık 1,5 GB olarak görüldü. Koordinatör kataloğu bu kayıtların her birini düğüm 1'e yönlendirecek biçimde hazırlandı; `wc -l` sonucu 1.000.000 satırdı. STATS ile düğümün canlı olduğu ve 1.000.000 kayıt bulunduğu kontrol edildi.

#### Hazırlık ve ölçüm komutları

```bash
T5_DIR=$(mktemp -d "$HOME/t5-test.XXXXXX")
go run ./cmd/t5-yukle -n 1000000 -klasor "$T5_DIR/dugum-1"
mkdir -p "$T5_DIR/bin" "$T5_DIR/koordinator"
go build -o "$T5_DIR/bin/" ./cmd/koordinator ./cmd/dugum ./cmd/sahte-embedder
awk 'BEGIN { for(i=1; i<=1000000; i++) printf "{\"shard\":%d,\"id\":%d,\"dugumler\":[1]}\n", i%256, i }' > "$T5_DIR/koordinator/katalog.log"
wc -l "$T5_DIR/koordinator/katalog.log"
KOPYA=1 YERLESIM=shard VERI="$T5_DIR/koordinator" EMBEDDER="$T5_DIR/bin/sahte-embedder" URETICI="" "$T5_DIR/bin/koordinator" -istemci 127.0.0.1:17000 -kume 127.0.0.1:17001 > "$T5_DIR/koordinator.log" 2>&1 &
"$T5_DIR/bin/dugum" -ad dugum-1 -koordinator 127.0.0.1:17001 -dinle 127.0.0.1:17101 -ilan 127.0.0.1:17101 -veri "$T5_DIR/dugum-1" -depo disk > "$T5_DIR/dugum.log" 2>&1 &
# Düğüm canlı olana kadar beklenir.
bash scripts/sor.sh STATS 127.0.0.1 17000
# Isınma sorgusu:
bash scripts/sor.sh "ASK 10 T5 kaydi 12345" 127.0.0.1 17000
# Aşağıdaki komut üç kez çalıştırıldı:
/usr/bin/time -f "Sure: %e saniye" bash scripts/sor.sh "ASK 10 T5 kaydi 12345" 127.0.0.1 17000
```

| Tekrar | ASK 10 süresi (sn) | Sonuç |
|---|---:|---|
| 1 | 0,75 | RESULTS 10 1/1 |
| 2 | 0,72 | RESULTS 10 1/1 |
| 3 | 0,71 | RESULTS 10 1/1 |
| Ortalama | **0,727** | 10 sonuç |

**Sonuç: BAŞARILI.** Üç sorgunun tamamı 2 saniyenin altında ve aynı 10 sonucu döndürdü. Ölçümden önce arama yapılarak önbellek ısıtıldı; önbelleğin doluluk oranı ayrıca ölçülmedi. Süre istemci tarafından ölçülen uçtan uca sorgu süresidir. T5 için doğrudan veri üretimi kullanılmıştır; bu deney bir milyon kaydın ADD üzerinden eklenmesi veya gerçek embedding modelinin anlamsal doğruluğunun testi değildir.


### T6 — Dört fiziksel makinede T1 + T2 provası (27 Aralık 2026)

**Sonuç: GECTI (grup provası).** Dört grup üyesi kendi bilgisayarından aynı yerel ağdaki tek kümeye katıldı. Beş depolama düğümü, disk deposu, shard yerleşimi, `KOPYA=2` ve deterministik `sahte-embedder` kullanıldı. Gerçek dil modeli bu testte çalıştırılmadı. Docker Compose için ayrı `t6` proje adı ve ayrı portlar kullanılarak önceki testlerin verileri korundu.

#### Makine ve düğüm dağılımı

| Fiziksel makine | Ortam | Yerel IP | Görev |
|---|---|---|---|
| A (Semiha) | Windows / Ubuntu WSL2, Docker | 192.168.1.9 | Koordinatör, düğüm 1 ve düğüm 2 |
| B | Windows / Ubuntu WSL2, Docker | 192.168.1.6 | Düğüm 3 |
| C | Windows / Ubuntu WSL2, Docker | 192.168.1.3 | Düğüm 4 |
| D | Windows / PowerShell, Docker | 192.168.1.4 | Düğüm 5 |

IP adresleri prova anındaki yerel ağ adresleridir; laboratuvarda güncel IP adresleri kullanılmalıdır.

#### Kurulum komutları

A makinesinde koordinatör:

```bash
docker compose -p t6 build koordinator
docker compose -p t6 run -d --no-deps --name t6-koordinator \
  -p 192.168.1.9:27000:7000 -p 192.168.1.9:27001:7001 \
  -e EMBEDDER=sahte-embedder -e URETICI= -e KOPYA=2 -e YERLESIM=shard koordinator
docker logs t6-koordinator
```

Her makinede düğüm imajı derlendi (`docker compose -p t6 build dugum`). Ardından her satır belirtilen makinede çalıştırıldı (PowerShell dahil):

```bash
# A — düğüm 1 ve 2
docker compose -p t6 run -d --no-deps --name t6-dugum-1 -p 192.168.1.9:27101:7100 dugum dugum -ad dugum-1 -koordinator t6-koordinator:7001 -dinle 0.0.0.0:7100 -ilan 192.168.1.9:27101 -veri /veri/dugum-1 -depo disk
docker compose -p t6 run -d --no-deps --name t6-dugum-2 -p 192.168.1.9:27102:7100 dugum dugum -ad dugum-2 -koordinator t6-koordinator:7001 -dinle 0.0.0.0:7100 -ilan 192.168.1.9:27102 -veri /veri/dugum-2 -depo disk
# B — düğüm 3
docker compose -p t6 run -d --no-deps --name t6-dugum-3 -p 192.168.1.6:27101:7100 dugum dugum -ad dugum-3 -koordinator 192.168.1.9:27001 -dinle 0.0.0.0:7100 -ilan 192.168.1.6:27101 -veri /veri/dugum-3 -depo disk
# C — düğüm 4
docker compose -p t6 run -d --no-deps --name t6-dugum-4 -p 192.168.1.3:27101:7100 dugum dugum -ad dugum-4 -koordinator 192.168.1.9:27001 -dinle 0.0.0.0:7100 -ilan 192.168.1.3:27101 -veri /veri/dugum-4 -depo disk
# D — düğüm 5
docker compose -p t6 run -d --no-deps --name t6-dugum-5 -p 192.168.1.4:27101:7100 dugum dugum -ad dugum-5 -koordinator 192.168.1.9:27001 -dinle 0.0.0.0:7100 -ilan 192.168.1.4:27101 -veri /veri/dugum-5 -depo disk
```

#### T1 aşaması — Yükleme ve dağılım

A makinesinde, beş düğüm canlı ve küme boşken:

```bash
T6_DIR=$(mktemp -d "$HOME/t6-test.XXXXXX")
awk 'BEGIN {
  for(i=1000000;i<1010000;i++)
    printf "ADD %d Test kaydi %d\n",i,i
  print "QUIT"
}' | docker exec -i t6-koordinator nc -N 127.0.0.1 7000 > "$T6_DIR/add.txt"
sort "$T6_DIR/add.txt" | uniq -c
docker exec t6-koordinator bash /kod/scripts/sor.sh STATS | tee "$T6_DIR/stats-once.txt"
```

10.000 ADD isteğinin tamamı `OK` döndürdü.

```text
DUGUM 1 192.168.1.9:27101 CANLI 4024
DUGUM 2 192.168.1.9:27102 CANLI 4023
DUGUM 3 192.168.1.6:27101 CANLI 3984
DUGUM 4 192.168.1.3:27101 CANLI 3984
DUGUM 5 192.168.1.4:27101 CANLI 3985
TOPLAM 10000
```

| Düğüm | Fiziksel kayıt | 4.000 ortalamadan sapma |
|---|---:|---:|
| 1 | 4.024 | +%0,60 |
| 2 | 4.023 | +%0,575 |
| 3 | 3.984 | -%0,40 |
| 4 | 3.984 | -%0,40 |
| 5 | 3.985 | -%0,375 |
| Toplam | 20.000 | |

Beklenen fiziksel kayıt sayısı 10.000 × 2 = 20.000, düğüm başına ortalama 4.000'dir. Beş düğüm de kabul edilen 3.200–4.800 aralığındadır. STATS çıktısındaki TOPLAM mantıksal kayıt sayısıdır; düğüm sayaçlarının toplamı fiziksel kopya sayısıdır.

#### T2 aşaması — Düğüm kaybı, GET ve ASK doğrulaması

Çökme öncesinde A makinesinde 20 sabit sorgunun yanıtı kaydedildi:

```bash
for i in $(seq 1 20); do
  docker exec t6-koordinator bash /kod/scripts/sor.sh "ASK 10 Test kaydi $i" > "$T6_DIR/once-$i.txt" || break
done
```

B makinesinde düğüm 3 zorla sonlandırıldı:

```bash
docker kill -s KILL t6-dugum-3
```

A makinesinde STATS ile düğüm 3'ün `OLU`, diğer dört düğümün `CANLI` olduğu doğrulandı. TOPLAM 10.000 olarak kaldı. Ölü düğümün sayaç değeri son bildirilen değer olup o anda erişilebilir olduğunu göstermez.

10.000 GET yanıtı, beklenen metinler ve sıralamayla bayt düzeyinde karşılaştırıldı:

```bash
awk 'BEGIN {
  for(i=1000000;i<1010000;i++)
    printf "GET %d\n",i
  print "QUIT"
}' | docker exec -i t6-koordinator nc -N 127.0.0.1 7000 > "$T6_DIR/get.txt"
awk 'BEGIN {
  for(i=1000000;i<1010000;i++)
    printf "TEXT Test kaydi %d\n",i
  print "BYE"
}' > "$T6_DIR/beklenen-get.txt"
if cmp -s "$T6_DIR/get.txt" "$T6_DIR/beklenen-get.txt"; then
  echo "GET TESTI GECTI: 10000/10000 kayit dogru"
else
  echo "GET TESTI KALDI"
fi
```

Çıktı: `GET TESTI GECTI: 10000/10000 kayit dogru`.

Düğüm 3 hâlâ kapalıyken aynı 20 sorgu gönderildi ve her sorgunun 10 sonuç satırı karşılaştırıldı:

```bash
for i in $(seq 1 20); do
  docker exec t6-koordinator bash /kod/scripts/sor.sh "ASK 10 Test kaydi $i" > "$T6_DIR/sonra-$i.txt"
done
for i in $(seq 1 20); do
  if [ "$(wc -l < "$T6_DIR/once-$i.txt")" -eq 11 ] &&
     [ "$(wc -l < "$T6_DIR/sonra-$i.txt")" -eq 11 ] &&
     diff -q <(tail -n +2 "$T6_DIR/once-$i.txt") <(tail -n +2 "$T6_DIR/sonra-$i.txt") > /dev/null; then
    echo "Sorgu $i: GECTI"
  else
    echo "Sorgu $i: KALDI"
  fi
done
```

20 sorgunun tamamı `GECTI` sonucunu verdi. İlk RESULTS satırı, cevap veren düğüm sayısı farklı olabileceğinden karşılaştırmaya dahil edilmedi; kalan on satırdaki ID, skor, metin ve sıralama birebir eşleşti.

#### Düğümü geri getirme ve sonuç

B makinesinde `docker start t6-dugum-3` çalıştırıldı. A makinesinden alınan son STATS çıktısı ilk dağılımla birebir aynıydı: beş düğüm de CANLI, düğüm 3 tekrar 3.984 kayıt bildirdi, toplam mantıksal kayıt sayısı 10.000 olarak kaldı.

| Kontrol | Sonuç |
|---|---|
| Fiziksel makine ve düğüm sayısı | 4 makine, 5 düğüm |
| ADD istekleri | 10.000/10.000 OK |
| Fiziksel kayıt dağılımı | 20.000 kopya; 5/5 düğüm aralıkta |
| Düğüm 3 SIGKILL sonrası | OLU, diğer 4 düğüm CANLI |
| Çökme sonrası GET | 10.000/10.000 doğru |
| Çökme sonrası ASK | 20/20 aynı sonuç |
| Yeniden başlatma | 5/5 CANLI, ilk kayıt sayaçları korundu |

**Yorum:** R=2 kopyalama, dengeli shard dağıtımı, alternatif kopyadan GET ve scatter-gather araması sayesinde tek düğüm kaybında test edilen verilerin erişilebilirliği ve sorgu sonuçları korundu. Düğümün yeniden başlatılınca aynı kayıt sayısıyla katılması disk tabanlı kurtarma ile uyumludur. Bu bir grup provasıdır; öğretmenin resmî laboratuvar demosunun veya ayrıca paylaşılacağı belirtilen referans ID listeleriyle doğrulamanın yerine geçmez. Gerçek modelle uçtan uca çalışma ayrı bir senaryoda gösterilecektir.

## 11. Performans ölçümleri

### M1 — Tek düğümde read ve mmap karşılaştırması (27 Aralık 2026)

Ölçüm: Rumeysa Alkan. Tek düğüm, `KOPYA=1`, shard yerleşimi, disk deposu ve sahte-embedder kullanıldı. 1.000.000 kayıt, 384 bileşenli vektörler, `vektor.dat` 1.544.000.000 bayt (1544 MB). STATS çıktısı: `DUGUM 1 127.0.0.1:7101 CANLI 1000000`, `TOPLAM 1000000`.

| Makine bilgisi | Değer |
|---|---|
| İşlemci | 12th Gen Intel Core i5-12450H |
| Disk | KXG80ZNV512G KIOXIA, SSD |
| İşletim sistemi / ortam | Windows, Docker Desktop, WSL2 |
| Linux çekirdeği | 6.18.58.1-microsoft-standard-WSL2 |
| Linux ortamında görünen RAM | 7,6 GiB (swap 2,0 GiB) |
| Go | 1.27.4 (linux/amd64) |

#### Ölçüm yöntemi ve komutlar

Teslim koduna dokunulmadı. Kodun salt okunur bağlandığı Docker konteynerinde `/tmp/m1-kod` altında geçici bir deney kopyası hazırlandı. Bir milyon kayıt doğrudan üretildi ve koordinatör kataloğuna her id için düğüm 1 bilgisi yazıldı. Düğümün geçici `M1Depo` adaptörü mmap için mevcut `DiskDepo.Ara` fonksiyonunu çağırdı; read için `os.ReadFile` ile bütün vektör dosyasını Go belleğine okuyup aynı `vektorTara` fonksiyonunu ve `Getir` ile metin okumayı kullandı. Her arama öncesi ve sonrası `unix.Getrusage(unix.RUSAGE_SELF, ...)` ile alınan minor/major fault sayaçlarının farkı kaydedildi. Bu sayaçlar arama süresince düğüm sürecinin bütün iş parçacıklarını kapsar.

İlk denemede read, koordinatörün normal 2 saniyelik RPC zaman aşımına takıldığı için (RESULTS 0) iki yöntemin tam sürelerini karşılaştırmak amacıyla **yalnızca deney kopyasındaki** zaman aşımı 60 saniyeye çıkarıldı. Aşağıdaki 12 geçerli ölçüm bu aynı deney yapılandırmasında alındı. Teslim edilen sürümün 2 saniyelik zaman aşımı ve kaynak kodu değiştirilmedi.

Hazırlık ve çalıştırmada kullanılan komutlar (geçici ölçüm adaptörü deney kopyasındadır):

```bash
docker run --rm -it -v "$PWD:/src:ro" -v t5-veri:/testveri:ro -w /src ghcr.io/omu-ceng-research/sysprog-go:latest bash
go run -buildvcs=false ./cmd/t5-yukle -n 1000000 -klasor /tmp/m1-veri
mkdir -p /tmp/m1-kod
cp -r /src/{go.mod,go.sum,dugum,koordinator,vektor,kumepb,cmd,scripts,kume.conf} /tmp/m1-kod/
cd /tmp/m1-kod
# Geçici dugum/m1_gecici.go adaptörü bu kopyaya eklendi.
sed -i 's/depo = d$/depo = dugum.M1Depo{DiskDepo: d}/' cmd/dugum/main.go
mkdir -p /tmp/m1-bin /tmp/m1-katalog
go build -buildvcs=false -o /tmp/m1-bin/ ./cmd/dugum ./cmd/koordinator ./cmd/sahte-embedder ./cmd/onbellek
awk 'BEGIN {for(i=1;i<=1000000;i++) printf "{\"id\":%d,\"shard\":%d,\"dugumler\":[1]}\n",i,i%256}' > /tmp/m1-katalog/katalog.log
# M1 için ölçüme özel zaman aşımı ayarı:
sed -i 's/context.WithTimeout(ctx, 2\*time.Second)/context.WithTimeout(ctx, 60*time.Second)/' koordinator/yerlesim.go
go build -buildvcs=false -o /tmp/m1-bin/koordinator ./cmd/koordinator
KOPYA=1 YERLESIM=shard VERI=/tmp/m1-katalog EMBEDDER=/tmp/m1-bin/sahte-embedder URETICI= /tmp/m1-bin/koordinator -conf kume.conf > /tmp/m1-koordinator.log 2>&1 &
/tmp/m1-bin/dugum -ad dugum-1 -koordinator 127.0.0.1:7001 -dinle 127.0.0.1:7101 -veri /tmp/m1-veri -depo disk > /tmp/m1-dugum.log 2>&1 &
# Düğüm canlı olup 1.000.000 kayıt görünene kadar beklenir.
bash scripts/sor.sh STATS
```

Sıcak önbellekte her tekrardan önce `cat /tmp/m1-veri/vektor.dat > /dev/null` ile dosya okundu ve `/tmp/m1-bin/onbellek durum /tmp/m1-veri/vektor.dat` ile %100 doğrulandı. Soğuk önbellekte her tekrardan önce `/tmp/m1-bin/onbellek bosalt /tmp/m1-veri/vektor.dat` ile sayfalar atıldı ve %0 doğrulandı. mmap için `rm -f /tmp/m1-read`, read için `touch /tmp/m1-read` komutuyla geçici adaptörün yöntemi seçildi. Her ölçümde aynı sorgu gönderildi:

```bash
time -p bash scripts/sor.sh "ASK 10 M1 deneme" > /tmp/m1-ask.txt
head -n 1 /tmp/m1-ask.txt
grep 'M1 ' /tmp/m1-dugum.log | tail -n 1
```

Tüm geçerli denemelerde `RESULTS 10 1/1` alındı. ASK süresi istemciden ölçülen gerçek süredir (`time -p` real); düğüm süresi ayrıca logdan alınmıştır.

#### Ham sonuçlar

| Önbellek | Yöntem | Tekrar | ASK süresi (sn) | Düğüm süresi (sn) | Minor fault | Major fault |
|---|---|---:|---:|---:|---:|---:|
| Sıcak | mmap | 1 | 0,76 | 0,738818 | 23983 | 0 |
| Sıcak | mmap | 2 | 0,76 | 0,758673 | 38968 | 0 |
| Sıcak | mmap | 3 | 0,71 | 0,707857 | 23337 | 0 |
| Sıcak | read | 1 | 2,74 | 2,730382 | 357501 | 0 |
| Sıcak | read | 2 | 3,69 | 3,686319 | 377447 | 0 |
| Sıcak | read | 3 | 1,54 | 1,538015 | 1 | 0 |
| Soğuk | mmap | 1 | 1,08 | 1,072088 | 31419 | 0 |
| Soğuk | mmap | 2 | 0,99 | 0,990317 | 39228 | 0 |
| Soğuk | mmap | 3 | 0,87 | 0,863667 | 24239 | 1 |
| Soğuk | read | 1 | 1,35 | 1,345721 | 384 | 0 |
| Soğuk | read | 2 | 1,60 | 1,597533 | 0 | 0 |
| Soğuk | read | 3 | 1,18 | 1,182411 | 0 | 0 |

**Üç tekrarın ortalaması:**

| Önbellek | Yöntem | ASK süresi (sn) | Düğüm süresi (sn) | Minor fault | Major fault |
|---|---|---:|---:|---:|---:|
| Sıcak | mmap | 0,743 | 0,735 | 28762,67 | 0 |
| Sıcak | read | 2,657 | 2,652 | 244983 | 0 |
| Soğuk | mmap | 0,980 | 0,975 | 31628,67 | 0,33 |
| Soğuk | read | 1,377 | 1,375 | 128 | 0 |

#### Yorum

- Bu ölçümde mmap, sıcak önbellekte read yönteminden yaklaşık 3,57 kat, soğuk önbellekte yaklaşık 1,40 kat hızlıdır. mmap dosyayı sanal adres alanına eşler ve bütün dosyayı ayrı bir Go tamponuna kopyalama zorunluluğunu ortadan kaldırır; ilk erişimlerde sayfa hataları oluşabilir.
- Minor fault, diskten sayfa getirmeden çözülebilen sayfa hatasıdır; major fault sayfanın getirilmesi için G/Ç gerektirir. read ile yapılan çekirdek içi dosya okumaları doğrudan uygulama sürecinin major fault sayısına eşit değildir. Bu nedenle major fault değerinin sıfır olması disk G/Ç yapılmadığı anlamına gelmez.
- Soğuk read denemelerinde sıcak read'e göre daha az minor fault ve daha kısa süre gözlenmiştir. Denemeler aynı düğüm sürecinde ardışık yapıldı; Go'nun önceki büyük bellek tahsislerini yeniden kullanması, çöp toplama, deneme sırası ve Docker/Windows'un alt önbellek katmanları bu farklılığı etkileyebilir. Linux sayfa önbelleğinin %0'a düştüğü görülmüş olsa da fiziksel diskin bütün önbellek katmanlarının boşaltıldığı sonucuna varılmamıştır. Bu sonuçlardan genel olarak soğuk read'in daha hızlı olduğu çıkarılamaz.


### M2 — Her kayıtta fsync ile ve fsync olmadan yazma (27 Aralık 2026)

Ölçüm: Semiha Karanfil. Tek `DiskDepo` üzerinde 1.000 ardışık `Kaydet` çağrısı, her iki durumda üç tekrar. Her kayıtta 384 bileşenli float32 vektör ve kısa bir metin kullanıldı. Ağ, koordinatör ve embedding üretimi ölçüme dahil değildir.

| Makine bilgisi | Değer |
|---|---|
| İşletim sistemi / ortam | Windows, Ubuntu WSL2 (Docker kullanılmadan doğrudan Go programı) |
| WSL'de görünen RAM | 7,6 GiB (swap 2,0 GiB) |
| Go | 1.26.0 (linux/amd64) |
| İşlemci modeli | 13th Gen Intel Core i7-13620H |
| Fiziksel disk modeli ve türü | WD PC SN740 SDDPNQD-512G-2006, SSD, 512 GB (Windows Get-PhysicalDisk) |

#### Ölçüm yöntemi ve komutlar

Asıl repo değiştirilmeden, main dalının bir kopyası geçici bir dizine çıkarıldı:

```bash
M2_DIR=$(mktemp -d "$HOME/m2-test.XXXXXX")
mkdir -p "$M2_DIR/proje"
git archive HEAD | tar -x -C "$M2_DIR/proje"
mkdir -p "$M2_DIR/proje/cmd/m2-olc"
```

Geçici `cmd/m2-olc/main.go` ölçüm programı, her çalıştırmada boş bir geçici veri dizininde `AcDiskDepo` ile depoyu açtı. 1.000 kaydın `Kaydet` çağrılarının toplam süresi `time.Since` ile ölçüldü; deponun açılması ve kapatılması ölçüme dahil edilmedi. Her başarılı çağrı sayıldı, hata halinde deney durduruldu. Saniyedeki kayıt sayısı, kayıt sayısının ölçülen süreye bölünmesiyle elde edildi.

Önce özgün disk kodu ile derleme ve üç tekrar yapıldı:

```bash
(cd "$M2_DIR/proje" && go build -o "$M2_DIR/fsync-var" ./cmd/m2-olc)
for i in 1 2 3; do
    echo "Olcum $i"
    "$M2_DIR/fsync-var"
done
```

Daha sonra **yalnızca geçici proje kopyasında** `dugum/disk.go` içindeki `Kaydet` fonksiyonunun metin ve vektör dosyalarına ait iki `Sync()` çağrısı kaldırıldı. Diğer kayıt mantığı değiştirilmeden aynı ölçüm tekrarlandı:

```bash
(cd "$M2_DIR/proje" && go build -o "$M2_DIR/fsync-yok" ./cmd/m2-olc)
for i in 1 2 3; do
    echo "Olcum $i"
    "$M2_DIR/fsync-yok"
done
```

#### Ham sonuçlar ve ortalamalar

| Tekrar | Kayıt sayısı | fsync ile süre (sn) | fsync ile kayıt/sn | fsync olmadan süre (sn) | fsync olmadan kayıt/sn |
|---|---:|---:|---:|---:|---:|
| 1 | 1.000 | 2,1333 | 468,75 | 0,0029 | 342.398,45 |
| 2 | 1.000 | 2,0665 | 483,90 | 0,0030 | 331.109,49 |
| 3 | 1.000 | 1,9575 | 510,85 | 0,0017 | 588.110,75 |
| Ortalama | 1.000 | 2,0524 | 487,83 | 0,0025 | 420.539,56 |

#### Yorum

Bu deneyde fsync'siz sürüm, üç tekrarın ortalama kayıt hızına göre yaklaşık 862 kat hızlıdır. `fsync` olmadan yazılar işletim sisteminin sayfa önbelleğinde kalabilir; bu nedenle ölçülen hız fiziksel diskin kalıcı yazma hızı değildir. fsync'siz denemelerin süreleri çok kısa olduğundan sonuçlar arasında belirgin değişkenlik vardır. Bu oran yalnızca bu deney koşulları için geçerlidir. Sistem çökmesi veya elektrik kesintisinde henüz kalıcı depolamaya aktarılmamış kayıtlar kaybolabileceği için fsync'siz sürüm ödevin kalıcılık şartını sağlamaz. Teslim edilen kaynak kodda her iki `Sync()` çağrısı korunmuştur. Deney sonrasında asıl repoda `git status` çıktısı temizdir.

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

### M4 — Düğüm sayısına göre ASK 10 gecikmesi (Bonus, 27 Aralık 2026)

Ölçüm: Esma Uslu (Görev B — shard koordinasyonu). Amaç, düğüm başına yaklaşık 4.000 kayıt tutularak 1, 3 ve 5 düğümlü kümelerde scatter-gather arama gecikmesini karşılaştırmaktır.

| Makine bilgisi | Değer |
|---|---|
| İşlemci | 12th Gen Intel(R) Core(TM) i7-1255U |
| Fiziksel disk | WD PC SN740 SDDPMQD-512G-1101, SSD, 512 GB |
| İşletim sistemi / ortam | Windows, Docker Desktop / WSL, Ubuntu 22.04.1 LTS |
| Linux ortamında görünen RAM | 7,6 GiB (swap 2,0 GiB) |

#### Ölçüm yöntemi ve komutlar

Bütün deneyler aynı bilgisayarda, disk deposu, shard yerleşimi, sahte-embedder ve **KOPYA=1** ile yapıldı. Kopya sayısı yalnızca yerel deney için geçici olarak 1'e ayarlandı; teslimin `kume.conf` dosyasındaki varsayılan KOPYA=2 değiştirilmedi. Her kümede 100 adet ASK 10 isteği tek eşzamanlı bağlantıyla gönderildi ve ölçüm üç kez tekrarlandı (toplam 900 sorgu).

Kümeler ayrı Docker Compose proje adlarıyla oluşturuldu. Koordinatör önce, düğümler daha sonra başlatıldı. Aşağıdaki hazırlık komutları yeni, boş bir proje için uygulanabilir (yerel `kume.conf` içinde `KOPYA=1` ve `YERLESIM=shard` ayarlanır; deney sonunda önceki değerler geri yüklenir). Sabit portlar nedeniyle aynı anda yalnızca bir deney kümesi çalıştırılır.

```bash
# Tek düğüm için örnek hazırlık
DEPO=disk EMBEDDER=sahte-embedder docker compose -p m4-tek-yeni up -d koordinator
DEPO=disk EMBEDDER=sahte-embedder docker compose -p m4-tek-yeni up -d --scale dugum=1 dugum
docker compose -p m4-tek-yeni exec koordinator bash /kod/scripts/sor.sh STATS
docker compose -p m4-tek-yeni exec koordinator yuk ekle -n 4000 -es 8
docker compose -p m4-tek-yeni exec koordinator bash /kod/scripts/sor.sh STATS
# Üç kez tekrarlanan sorgu ölçümü:
docker compose -p m4-tek-yeni exec koordinator yuk sor -n 100 -k 10
```

Üç ve beş düğümlü deneylerde aynı yöntem, sırasıyla `m4-uc-yeni` (3 düğüm, 12.000 kayıt) ve `m4-bes` (5 düğüm, 20.000 kayıt) proje adlarıyla uygulandı:

```bash
docker compose -p m4-uc-yeni exec koordinator yuk ekle -n 12000 -es 8
docker compose -p m4-uc-yeni exec koordinator bash /kod/scripts/sor.sh STATS
docker compose -p m4-uc-yeni exec koordinator yuk sor -n 100 -k 10

docker compose -p m4-bes exec koordinator yuk ekle -n 20000 -es 8
docker compose -p m4-bes exec koordinator bash /kod/scripts/sor.sh STATS
docker compose -p m4-bes exec koordinator yuk sor -n 100 -k 10
```

#### Kayıt dağılımı

| Düğüm sayısı | Düğüm başına kayıt | Toplam kayıt |
|---:|---|---:|
| 1 | 4.000 (hedef) | 4.000 (hedef) |
| 3 | 4.031 / 3.985 / 3.984 | 12.000 |
| 5 | 4.063 / 3.984 / 3.984 / 3.984 / 3.985 | 20.000 |

Üç ve beş düğümlü kümelerde kayıt sayıları STATS çıktısıyla doğrulandı. Shard dağılımı nedeniyle düğüm başına kayıt sayıları tam eşit değil, yaklaşık eşittir (4.000 hedefine göre en büyük fark %1,575). Tek düğümlü yeniden kurulan kümenin yükleme sonrası STATS çıktısı bu rapor için ayrıca kaydedilmedi; 4.000 kayıt deney hedefidir. İlk hatalı denemelerde düğümler 127.0.0.1 adresini ilan ettiğinden koordinatörden erişilemiyordu; bu denemeler ölçüm tablosuna dahil edilmedi. Yeni kümelerde sorgu cevapları tüm düğümlerin katıldığını doğruladı.

#### Ham ölçüm sonuçları

Her satır 100 ASK isteğinin ölçümünü göstermektedir. Gecikmeler milisaniye (ms) cinsindendir.

| Düğüm | Tekrar | Ort. gecikme (ms) | p50 (ms) | p95 (ms) | p99 (ms) | ASK/sn | Tam düğüm katılımlı cevap |
|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1 | 3,22 | 3,10 | 3,96 | 4,59 | 309,9 | 100 (1/1) |
| 1 | 2 | 3,14 | 3,01 | 3,83 | 4,29 | 318,2 | 100 (1/1) |
| 1 | 3 | 3,16 | 3,07 | 3,86 | 4,20 | 315,4 | 100 (1/1) |
| 3 | 1 | 4,93 | 4,59 | 6,01 | 27,51 | 202,4 | 100 (3/3) |
| 3 | 2 | 4,56 | 4,57 | 4,98 | 5,49 | 218,7 | 100 (3/3) |
| 3 | 3 | 4,48 | 4,40 | 5,26 | 7,17 | 222,8 | 100 (3/3) |
| 5 | 1 | 5,54 | 5,31 | 6,99 | 8,95 | 180,4 | 100 (5/5) |
| 5 | 2 | 5,26 | 5,20 | 5,76 | 5,99 | 189,9 | 100 (5/5) |
| 5 | 3 | 5,97 | 5,58 | 7,54 | 8,92 | 167,3 | 100 (5/5) |

**Üç tekrarın aritmetik ortalaması:**

| Düğüm sayısı | Toplam kayıt (deney hedefi) | Ortalama ASK gecikmesi (ms) | Ortalama ASK/sn | Tam düğüm katılımlı cevap |
|---:|---:|---:|---:|---|
| 1 | 4.000 | **3,17** | 314,5 | 300/300 |
| 3 | 12.000 | **4,66** | 214,6 | 300/300 |
| 5 | 20.000 | **5,59** | 179,2 | 300/300 |

```text
Ortalama ASK gecikmesi (ms)
1 düğüm  | █████████████       3,17
3 düğüm  | ███████████████████ 4,66
5 düğüm  | ██████████████████████ 5,59
```

#### Yorum

Scatter-gather yaklaşımında koordinatör sorguyu canlı düğümlere paralel gönderir, düğümlerin yerel sonuçlarını toplar ve birleştirerek en iyi 10 sonucu seçer. Birleştirme, ağ iletişimi ve en yavaş düğümün yanıtını bekleme ek maliyet yaratabilir.

Ölçülen ortalama gecikme 1 düğümde 3,17 ms, 3 düğümde 4,66 ms, 5 düğümde 5,59 ms'dir. Üç düğümden beş düğüme geçildiğinde doğrulanan toplam kayıt sayısı %66,7 artmasına rağmen gecikme yaklaşık %20 artmıştır. Tek düğümden beş düğüme geçişte hedef veri miktarı beş katına çıkarken gecikme yaklaşık 1,76 katına çıkmıştır. Tüm geçerli sorgularda bütün düğümler cevap vermiştir. Bu sonuçlar, veri miktarıyla doğrusal artmayan gecikme beklentisiyle uyumludur. Ancak deneyde seri arama karşılaştırması yapılmadığından paralelliğin sağladığı hızlanma doğrudan ölçülmemiştir. Ayrıca düğümler aynı fiziksel makinenin kaynaklarını paylaşmaktadır; sonuçlar ayrı fiziksel makinelerdeki ölçeklenmeyi kanıtlamaz. Tam düğüm katılımı, tek başına sonuç sıralamasının doğruluğunu da kanıtlamaz.

### M5 — Hızlı disk G/Ç ve sıfır kopya (Bonus, 27 Aralık 2026)

Ölçüm: Rumeysa Alkan. M1 ile aynı bilgisayar ve Docker/WSL2 ortamı (Intel Core i5-12450H, KIOXIA SSD, Linux ortamında 7,6 GiB RAM), aynı 1.000.000 kayıtlık, 1544 MB vektör dosyası kullanıldı. Ödevdeki M5 seçeneklerinden B ve C gerçekleştirildi. Deneye özel kod ve dosyalar konteynerin geçici klasöründe kaldı; teslim koduna eklenmedi.

#### M5-B — mmap aramasında MADV_SEQUENTIAL ve MADV_WILLNEED

M1 deneyindeki geçici kod kopyasında, salt okunur `unix.Mmap` başarılı olduktan sonra `/tmp/m5-ipucu` dosyası varsa aşağıdaki iki ipucu birlikte verildi; çağrı hatasında eşleme bırakılarak hata döndürüldü. İpucu dosyası yoksa normal mmap yolu çalıştı.

```go
unix.Madvise(alan, unix.MADV_SEQUENTIAL)
unix.Madvise(alan, unix.MADV_WILLNEED)
```

`MADV_SEQUENTIAL` sıralı erişim beklendiğini, `MADV_WILLNEED` ise bu sayfalara yakında ihtiyaç duyulacağını çekirdeğe bildirir. Bunlar tavsiyedir, hızlanma garantisi vermez.

M1'in geçici `/tmp/m1-kod` klasöründe düğüm yeniden derlenip başlatıldı (`KOPYA=1`, sahte-embedder, disk modu, tek düğüm ve M1'in 60 saniyelik deney zaman aşımı korundu). STATS bir milyon kayıt gösterdi. read modu kapatıldı. İlk ısınma sorgusundan sonra aşağıdaki dört koşulda üçer kez aynı ASK 10 sorgusu gönderildi.

```bash
go build -buildvcs=false -o /tmp/m1-bin/dugum ./cmd/dugum
# Önceki deney düğümü düzgünce durdurulup aynı parametrelerle yeniden başlatıldı.
/tmp/m1-bin/dugum -ad dugum-1 -koordinator 127.0.0.1:7001 -dinle 127.0.0.1:7101 -veri /tmp/m1-veri -depo disk > /tmp/m1-dugum.log 2>&1 &
rm -f /tmp/m1-read /tmp/m5-ipucu
bash scripts/sor.sh "ASK 10 M5 deneme" > /dev/null
for onbellek in SICAK SOGUK; do
    for ipucu in YOK VAR; do
        if [ "$ipucu" = VAR ]; then
            touch /tmp/m5-ipucu
        else
            rm -f /tmp/m5-ipucu
        fi
        for i in 1 2 3; do
            if [ "$onbellek" = SICAK ]; then
                cat /tmp/m1-veri/vektor.dat > /dev/null
                /tmp/m1-bin/onbellek durum /tmp/m1-veri/vektor.dat
            else
                /tmp/m1-bin/onbellek bosalt /tmp/m1-veri/vektor.dat
            fi
            time -p bash scripts/sor.sh "ASK 10 M5 deneme" > /tmp/m5-ask.txt
            head -n 1 /tmp/m5-ask.txt
            grep -q '^RESULTS 10 ' /tmp/m5-ask.txt || break 3
            grep 'M1 mmap' /tmp/m1-dugum.log | tail -n 1
        done
    done
done
```

Her sorgudan hemen önce sıcak koşulda %100, soğuk koşulda %0 Linux sayfa önbelleği doluluğu görüldü. Tüm 12 denemede `RESULTS 10 1/1` alındı. Aşağıdaki ASK süreleri uçtan uca `time -p` gerçek süreleridir.

| Önbellek | İpucu | Tekrar | ASK (sn) | Düğüm (sn) | Minor fault | Major fault |
|---|---|---:|---:|---:|---:|---:|
| Sıcak | Yok | 1 | 0,68 | 0,679457 | 31356 | 0 |
| Sıcak | Yok | 2 | 0,65 | 0,652568 | 31344 | 0 |
| Sıcak | Yok | 3 | 0,71 | 0,709460 | 39213 | 0 |
| Sıcak | Var | 1 | 0,64 | 0,641271 | 23613 | 0 |
| Sıcak | Var | 2 | 0,62 | 0,618952 | 23627 | 0 |
| Sıcak | Var | 3 | 0,65 | 0,651456 | 23526 | 0 |
| Soğuk | Yok | 1 | 0,90 | 0,900131 | 23595 | 1 |
| Soğuk | Yok | 2 | 0,82 | 0,818199 | 23603 | 1 |
| Soğuk | Yok | 3 | 0,88 | 0,883943 | 23600 | 1 |
| Soğuk | Var | 1 | 1,47 | 1,465679 | 23603 | 146 |
| Soğuk | Var | 2 | 1,28 | 1,280735 | 23588 | 156 |
| Soğuk | Var | 3 | 1,36 | 1,363744 | 23592 | 152 |

**Üç tekrarın ortalaması:**

| Önbellek | İpucu | ASK (sn) | Düğüm (sn) | Minor fault | Major fault |
|---|---|---:|---:|---:|---:|
| Sıcak | Yok | 0,680 | 0,680 | 33971 | 0 |
| Sıcak | Var | 0,637 | 0,637 | 23588,67 | 0 |
| Soğuk | Yok | 0,867 | 0,867 | 23599,33 | 1 |
| Soğuk | Var | 1,370 | 1,370 | 23594,33 | 151,33 |

**Yorum:** Sıcak önbellekte iki ipucu birlikte verildiğinde ortalama ASK süresi yaklaşık %6,4 kısaldı. Soğuk önbellekte ise yaklaşık %58 uzadı; major page fault ortalaması 1'den 151,33'e yükseldi. Çekirdeğin normal yeniden okuma/önceden getirme davranışı zaten etkili olabilir; açık ipuçları sayfaların getirilme ve geri kazanılma düzenini değiştirebilir, ek G/Ç beklemelerine yol açabilir. Deneyde iki ipucu birlikte kullanıldığı ve koşullar ardışık çalıştırıldığı için fark tek bir ipucuna kesin olarak bağlanamaz. Docker/WSL2 ve ana işletim sisteminin alt önbellek katmanları da sonucu etkileyebilir. Sonuç, madvise'in her durumda hızlandırmadığını göstermektedir.

#### M5-C — Ham TCP'de read+write ve sendfile

Aynı konteynerde iki ayrı süreç yerel TCP (`127.0.0.1:7901`) üzerinden haberleştirildi. Gönderici her seferinde 1.544.000.000 baytlık vektör dosyasını aktardı. Alıcı, alıcı diskinin yazma maliyetini ölçümden ayırmak için gelen veriyi tüketti ve okuduğu bayt sayısını göndericiye bildirdi. Gönderici bu sayının dosya boyutuna eşit olduğunu doğruladı. Bu deney kalıcı bir kopyanın diske yazılmasını veya fiziksel makineler arası ağ bant genişliğini ölçmez.

Geçici `/tmp/m5-aktar.go` programında readwrite modunda 64 KiB tamponlu `f.Read` + `conn.Write` döngüsü; sendfile modunda `io.Copy(conn, f)` kullanıldı. Go'nun Linux'ta TCP soketine dosya aktarımında sendfile kullanması strace ile doğrulandı. Göndericinin aktarım süresi bağlantı kurulduktan sonra gönderme ve alıcı onayını almayı kapsar; çekirdek CPU süresi `syscall.Getrusage(syscall.RUSAGE_SELF, ...)` çağrıları arasındaki `Stime` (sistem CPU zamanı) farkıdır. Alıcı sürecinin CPU zamanı bu sayıya dahil değildir.

`/tmp/m5-aktar.go` geçici ölçüm programının derlenmesi ve üçer süre/CPU ölçümünde kullanılan komutlar:

```bash
go build -buildvcs=false -o /tmp/m5-aktar /tmp/m5-aktar.go
for yontem in readwrite sendfile; do
    for i in 1 2 3; do
        echo "M5-C $yontem Tekrar $i"
        cat /tmp/m1-veri/vektor.dat > /dev/null
        /tmp/m5-aktar al &
        alici=$!
        sleep 0.3
        /tmp/m5-aktar "$yontem" /tmp/m1-veri/vektor.dat
        wait "$alici"
    done
done
```

| Yöntem | Tekrar | Aktarım süresi (sn) | Gönderici çekirdek CPU (sn) | Alınan bayt |
|---|---:|---:|---:|---:|
| read+write | 1 | 0,6170 | 0,6261 | 1544000000 |
| read+write | 2 | 0,5711 | 0,5859 | 1544000000 |
| read+write | 3 | 0,5231 | 0,5282 | 1544000000 |
| sendfile | 1 | 0,2917 | 0,0797 | 1544000000 |
| sendfile | 2 | 0,3283 | 0,0839 | 1544000000 |
| sendfile | 3 | 0,2990 | 0,0719 | 1544000000 |

| Yöntem | Ortalama aktarım süresi (sn) | Ortalama çekirdek CPU (sn) |
|---|---:|---:|
| read+write | 0,5704 | 0,5801 |
| sendfile | 0,3063 | 0,0785 |

Sistem çağrısı sayımları ayrı denemelerde yapıldı (strace'in oluşturduğu ek yük nedeniyle bu denemeler yukarıdaki süre ortalamalarına katılmadı):

```bash
for yontem in readwrite sendfile; do
    /tmp/m5-aktar al &
    alici=$!
    sleep 0.3
    strace -f -c -e trace=read,write,sendfile \
        /tmp/m5-aktar "$yontem" /tmp/m1-veri/vektor.dat
    wait "$alici"
done
```

| İzlenen sistem çağrısı | read+write | sendfile |
|---|---:|---:|
| read | 23570 | 10 |
| write | 23561 | 1 |
| sendfile | 0 | 3085 |
| Toplam | 47131 | 3096 |
| Hata döndüren çağrı | 0 | 10 (9 sendfile, 1 read) |

Her iki strace denemesinde de 1.544.000.000 bayt başarıyla alındı. Hata döndüren sistem çağrılarının errno değerleri özet çıktıda bulunmadığından kesin nedeni belirlenmemiştir; aktarımın tamamlanması bu çağrıların nihai veri aktarımını engellemediğini gösterir. Sayımlar gönderici sürecindeki çalışma zamanı çağrılarını da kapsar ve yalnızca filtrelenen üç çağrıya aittir.

**Yorum:** sendfile yöntemi bu deneyde yaklaşık 1,86 kat hızlıdır; çekirdek CPU süresi yaklaşık %86,5 azalmıştır. İzlenen üç sistem çağrısının toplamı 47.131'den 3.096'ya düşmüştür (yaklaşık %93,4 azalma). Normal döngüde dosya verisi çekirdekten kullanıcı tamponuna, sonra soket için yeniden çekirdeğe kopyalanırken sendfile dosya-soket aktarımında bu kullanıcı alanı ara kopyasını önler. Go'nun `io.Copy` çağrısının sendfile kullandığı 3.085 sistem çağrısıyla gözlenmiştir. Çekirdek CPU zamanı, çok iş parçacıklı süreçte duvar saati süresinden büyük olabilir. Ölçüm yerel TCP ve sıcak kaynak dosya önbelleği koşullarına aittir; ayrı makinelerdeki gerçek ağ hızına doğrudan genellenemez.

## 12. Gerçek embedding ve dil modeliyle uçtan uca demo (27 Aralık 2026)

**Sonuç: BAŞARILI (örnek masal üzerinde grup provası).** T6'nın sentetik verilerinden ayrı bir Docker Compose projesi (`demo`) kullanıldı. Böylece `sahte-embedder` ile üretilmiş vektörler gerçek embedding modelinin vektörleriyle karıştırılmadı. Dört fiziksel bilgisayar aynı ağda çalıştı; `KOPYA=2`, `YERLESIM=shard`, `DEPO=disk`, `EMBEDDER=model-embedder` kullanıldı.

#### Makine dağılımı

| Makine | IP | Görev |
|---|---|---|
| A (Semiha) | A_IP | Koordinatör, gerçek embedder, düğüm 1 ve 2 |
| B | B_IP | Düğüm 3 ve 4 |
| C | C_IP | Qwen3.5-4B model sunucusu (port 8081) |
| D | D_IP | Düğüm 5 (PowerShell) |

IP sütununda ve komutlarda A_IP, B_IP, C_IP, D_IP yer tutucularıdır; çalıştırmadan önce ilgili makinenin güncel yerel adresiyle değiştirilmelidir. Gerçek ağ adresleri yeni demo bölümünde yayımlanmamıştır.

C bilgisayarında önceden indirilmiş Qwen3.5-4B modeli kullanıldı. Model sunucusuna erişim koordinatör makinesinden doğrulandı. GPU kullanımı ayrıca ölçülmedi.

#### Kurulum

A makinesinde yeniden derleme sırasında GHCR TLS sertifika doğrulama hatası alındığından sertifika kontrolü devre dışı bırakılmadan önceden başarıyla derlenmiş koordinatör imajı etiketlendi ve kullanıldı:

```bash
docker tag vektor-deposu-koordinator:latest demo-koordinator:latest
docker compose -p demo run -d --no-deps --pull never --name demo-koordinator \
  -p A_IP:28000:7000 -p A_IP:28001:7001 \
  -e EMBEDDER=model-embedder -e URETICI=http://C_IP:8081 \
  -e KOPYA=2 -e YERLESIM=shard koordinator
docker logs demo-koordinator
```

Koordinatör günlüğünde gerçek embedder'ın 3,3 saniyede yüklendiği ve hazır olduğu görüldü. Düğüm çalıştıran A, B ve D makinelerinde T6'da kullanılan yerel düğüm imajları `docker tag t6-dugum:latest demo-dugum:latest` ile etiketlendi. Aşağıdaki komutlar ilgili makinelerde çalıştırıldı:

```bash
# A
docker compose -p demo run -d --no-deps --pull never --name demo-dugum-1 -p A_IP:28101:7100 dugum dugum -ad dugum-1 -koordinator demo-koordinator:7001 -dinle 0.0.0.0:7100 -ilan A_IP:28101 -veri /veri/dugum-1 -depo disk
docker compose -p demo run -d --no-deps --pull never --name demo-dugum-2 -p A_IP:28102:7100 dugum dugum -ad dugum-2 -koordinator demo-koordinator:7001 -dinle 0.0.0.0:7100 -ilan A_IP:28102 -veri /veri/dugum-2 -depo disk
# B
docker compose -p demo run -d --no-deps --pull never --name demo-dugum-3 -p B_IP:28101:7100 dugum dugum -ad dugum-3 -koordinator A_IP:28001 -dinle 0.0.0.0:7100 -ilan B_IP:28101 -veri /veri/dugum-3 -depo disk
docker compose -p demo run -d --no-deps --pull never --name demo-dugum-4 -p B_IP:28102:7100 dugum dugum -ad dugum-4 -koordinator A_IP:28001 -dinle 0.0.0.0:7100 -ilan B_IP:28102 -veri /veri/dugum-4 -depo disk
# D (PowerShell)
docker compose -p demo run -d --no-deps --pull never --name demo-dugum-5 -p D_IP:28101:7100 dugum dugum -ad dugum-5 -koordinator A_IP:28001 -dinle 0.0.0.0:7100 -ilan D_IP:28101 -veri /veri/dugum-5 -depo disk
```

#### Masalın yüklenmesi

A makinesinde:

```bash
docker exec demo-koordinator bash /kod/scripts/sor.sh STATS
docker exec demo-koordinator bash /kod/scripts/yukle.sh /kod/veri/ornek-masal.txt
docker exec demo-koordinator bash /kod/scripts/sor.sh STATS
```

Başlangıçta beş düğümün tamamı CANLI ve TOPLAM 0 idi. Yükleme ve son STATS çıktısı (yerel adresler yer tutucularla gösterilmiştir):

```text
OK: 50   ERROR: 0
Süre: 2.27 sn

DUGUM 1 A_IP:28101 CANLI 20
DUGUM 2 A_IP:28102 CANLI 20
DUGUM 3 B_IP:28101 CANLI 20
DUGUM 4 B_IP:28102 CANLI 20
DUGUM 5 D_IP:28101 CANLI 20
TOPLAM 50
```

50 mantıksal kayıt, R=2 ile 100 fiziksel kopyaya dönüştürüldü. Her düğümde 20 kayıt bulundu. 2,27 saniye tek yükleme denemesinin süresidir; üç tekrarlı bir performans ölçümü olarak raporlanmamıştır.

#### Anlamsal arama ve doğal dilde cevap

```bash
docker exec demo-koordinator bash /kod/scripts/sor.sh "ASK 5 Edric Holt'un atının adı neydi?"
docker exec demo-koordinator bash /kod/scripts/sor.sh "ANSWER 5 Edric Holt'un atının adı neydi?"
```

ASK yanıtının başlığı `RESULTS 5 5/5` idi; beş düğümün tamamı cevap verdi. Atın adını içeren kanıt ikinci sırada çıktı (id 23); doğrudan adı belirten id 7 de beşinci sırada yer aldı. Qwen3.5-4B ile ANSWER çıktısı:

```text
ANSWER Edric Holt'un atının adı Fırtına idi.
```

#### 25 soruluk referans arama testi

```bash
docker exec demo-koordinator yuk soru-testi -k 5 /kod/veri/ornek-sorular.txt
docker exec demo-koordinator yuk soru-testi -k 10 /kod/veri/ornek-sorular.txt
```

| Ölçüt | Hazır referans sistem (`veri/ornek-sorular.txt`) | Dağıtık disk deposu |
|---|---:|---:|
| İlk 5 sonuçta kanıt | 21/25 | 21/25 (%84) |
| İlk 10 sonuçta kanıt | 21/25 | 21/25 (%84) |

| İlk uygun kanıtın sırası | Soru sayısı (ASK 5) |
|---|---:|
| 1 | 18 |
| 2 | 1 |
| 4 | 1 |
| 5 | 1 |
| Bulunamadı | 4 |

Bulunamayan dört soru, öğretmenin örnek soru dosyasında özellikle embedding modelinin zorlandığı belirtilen son dört soruyla aynıdır. Başarı sayısı ve bulunamayan sorular referansla örtüşmektedir; referansın bütün ID listeleriyle ayrı bir birebir karşılaştırma yapılmamıştır.

**Yorum:** Gerçek embedder ile metinlerin dağıtık disk depolarına yerleştirilmesi, paralel arama sonuçlarının koordinatörde birleştirilmesi ve seçilen bağlamın ayrı bir fiziksel makinedeki dil modeline gönderilerek doğru doğal dil cevabına dönüştürülmesi bu örnekte uçtan uca gösterildi. 25 soruluk test arama doğruluğunu (kanıtın ilk k içinde bulunmasını) ölçer; dil modelinin 25 soruya cevap doğruluğu ölçülmemiştir. Bu prova öğretmenin örnek masalı üzerindedir; gruba özel masal ayrıca yüklenip gösterilebilir.


## 13. İş bölümü ve grup üyelerinin katkıları

Aşağıdaki tablo grubun fiilen uyguladığı iş bölümünü göstermektedir.

| Grup üyesi | Görev ve sorumluluk | Ölçüm ve test katkısı |
|---|---|---|
| Semiha Karanfil | Görev A — Disk yazma ve kurtarma: dosya biçimleri, kalıcı yazma sırası, `fsync`, idempotent kayıt, CRC doğrulama ve `ftruncate` ile kurtarma | M2, T5 testinin yürütülmesi |
| Rumeysa Alkan | Görev A — `mmap` ile arama, eşlemenin büyütülmesi ve eşzamanlı arama/yazma | M1, M5, T5 veri üretimi |
| Esma Sultan Uslu | Görev B — Shard dağıtımı, sorgulama, kalıcı katalog ve koordinatör kurtarma | M4, T1 dağılım hesabı |
| Şevval Sofuoğlu | Çökme testi scripti (`scripts/cokme-testi.sh`) ve kabul testlerinin yürütülmesi | T1–T4, M3 |

### Ortak çalışmalar

- **T6 çok makineli prova:** Dört üye birlikte, kendi fiziksel bilgisayarlarıyla tek bir kümeye katılarak kurulumu, 10.000 kayıt yükleme ve dağılım kontrolünü, düğüm çökmesini, GET/ASK doğrulamasını ve düğümün yeniden başlatılmasını ortak yürütmüştür.
- **Gerçek model demosu:** Dört üye koordinatör, gerçek embedder, depolama düğümleri ve Qwen3.5-4B sunucusunu farklı makinelerde birlikte çalıştırmış; örnek masalı yükleyip ASK ve ANSWER sonuçlarını doğrulamıştır.
- Bileşenlerin entegrasyonu ve test sonuçlarının değerlendirilmesi ortak yürütülmüştür.
