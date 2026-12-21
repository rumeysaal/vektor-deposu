package koordinator

import (
	"bufio"
	"context"
	"encoding/json"
	"errors" // New
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"vektordeposu/kumepb"
	"vektordeposu/vektor" // Sonuc
)

// Yerlesim, kayıtların hangi düğümlerde saklanacağına karar veren ve kayıtları
// o düğümlerden geri toplayan katmandır. İstemci sunucusu (sunucu.go) yalnızca
// bu arayüzü kullanmaktadır; kume.conf'taki YERLESIM değeriyle seçilmektedir:
//
//	YERLESIM=basit   BasitYerlesim (basit_yerlesim.go): hazır, geçici
//	YERLESIM=shard   ShardYerlesim (aşağıda): ★ sizin yazacağınız
type Yerlesim interface {
	// Ekle, kaydı R düğüme yazmaktadır. nil döndüyse kayıt R düğümde fsync ile
	// yazılmış ve katalog da diske fsync ile yazılmıştır ("OK bir sözdür").
	// Hatalar: ErrVar, ErrYetersizKopya.
	Ekle(ctx context.Context, id uint64, metin string, v []byte) error

	// Getir, kaydın metnini kopyaların bulunduğu düğümlerden okumaktadır.
	// Hatalar: ErrBulunamadi (katalogda yok), ErrErisilemez (bütün kopyalar ölü).
	Getir(ctx context.Context, id uint64) (string, error)

	// Sor, soru vektörüne en yakın k kaydı bulmaktadır. cevapVeren/sorgulanan,
	// istemciye "RESULTS n 4/5" biçiminde bildirilmektedir.
	Sor(ctx context.Context, v []byte, k int) (sonuclar []vektor.Sonuc, cevapVeren, sorgulanan int, err error)

	// Toplam, katalogdaki kayıt sayısıdır (STATS çıktısının TOPLAM satırı).
	Toplam() int
}

var (
	ErrVar           = errors.New("VAR")
	ErrYetersizKopya = errors.New("YETERSIZ_KOPYA")
	ErrBulunamadi    = errors.New("NOT_FOUND")
	ErrErisilemez    = errors.New("ERISILEMEZ")
	ErrYapilmadi     = errors.New("henüz yazılmadı")
)

// ★★★ BURADAN SONRASI SİZİN YAZACAĞINIZ KISIMDIR (Görev B: shard koordinasyonu) ★★★
//
// ShardYerlesim, kayıtları shard'lara bölmekte ve her shard'ı R düğümde
// saklamaktadır. Ayrıntılar ödev dokümanının "Görev B" bölümündedir. Özet:
//
//   - Shard haritası: hangi shard hangi düğümlerde? Shard sayısını, id → shard
//     eşlemesini ve yeni katılan düğümlerin nasıl kullanılacağını kurgulayınız.
//     Yük dengesi ölçütü: 10.000 ADD sonrasında her düğümdeki kayıt sayısı
//     ortalamanın ±%20'si içinde olmalıdır.
//   - Ekle: id katalogda varsa ErrVar. Aynı id için eşzamanlı iki Ekle'den yalnızca
//     biri başarılı olmalıdır. R düğüme Kaydet isteklerini PARALEL gönderiniz
//     (zaman aşımı 3 sn); başarısız olanların yerine başka canlı düğüm deneyiniz.
//     R onay toplanamazsa ErrYetersizKopya. R onay geldiyse katalog.log'a ekleyiniz
//     → fsync → nil.
//   - Katalog: katalog.log yalnızca sona ekleme ile yazılmaktadır, biçimi sizin
//     tasarımınızdır. Koordinatör kill -9 ile öldürülüp yeniden başlatıldığında
//     katalog diskten yüklenmelidir. Katalogda olmayan bir id, bir düğümde bulunsa
//     bile hiçbir cevapta görünmemelidir.
//   - Getir: kopyaları sırayla deneyiniz (canlılar önce, her biri 1 sn zaman aşımı).
//     Hiçbiri cevap vermezse ErrErisilemez.
//   - Sor: bütün canlı düğümlere PARALEL sorunuz (zaman aşımı 2 sn), sonuçları
//     birleştiriniz, aynı id'yi bir kez sayınız, katalogda olmayanları atınız,
//     en iyi k taneyi döndürünüz (vektor.EnIyiK hazırdır).
//
// Düğümlerin listesi ve onlara gRPC istemcisi kume.go'dadır:
// kume.CanliUyeler(), kume.Uye(id), kume.Istemci(id).

// 6.1: Shard numarasi ve katalog kaydi.
const shardSayisi = 256

func shardID(id uint64) uint64 { return id % shardSayisi }

type katalogKayit struct {
	Shard    uint64   `json:"shard"`
	ID       uint64   `json:"id"`
	Dugumler []uint32 `json:"dugumler"`
}

type ShardYerlesim struct {
	kume  *Kume
	kopya int    // R
	veri  string // katalog.log'un klasörü

	mu            sync.RWMutex
	katalog       map[uint64][]uint32
	shardHaritasi map[uint64][]uint32
	logYolu       string
	logDosya      *os.File

	kilitMu sync.Mutex
	idKilit map[uint64]*sync.Mutex
}

// YeniShardYerlesim, katalogu diskten yükleyip yerleşimi hazırlamaktadır.
func YeniShardYerlesim(kume *Kume, kopya int, veri string) (*ShardYerlesim, error) {
	if kume == nil {
		return nil, errors.New("kume nil olamaz")
	}
	if kopya <= 0 {
		kopya = 1
	}
	if veri == "" {
		veri = "."
	}
	if err := os.MkdirAll(veri, 0o755); err != nil {
		return nil, err
	}

	yol := filepath.Join(veri, "katalog.log")
	y := &ShardYerlesim{
		kume:          kume,
		kopya:         kopya,
		veri:          veri,
		logYolu:       yol,
		katalog:       make(map[uint64][]uint32),
		shardHaritasi: make(map[uint64][]uint32),
		idKilit:       make(map[uint64]*sync.Mutex),
	}

	if err := y.katalogYukle(); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(yol, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	y.logDosya = f
	return y, nil
}

func (y *ShardYerlesim) katalogYukle() error {
	f, err := os.OpenFile(y.logYolu, os.O_CREATE|os.O_RDONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	tarayici := bufio.NewScanner(f)
	tarayici.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	for tarayici.Scan() {
		satir := tarayici.Bytes()
		if len(satir) == 0 {
			continue
		}
		var rec katalogKayit
		if err := json.Unmarshal(satir, &rec); err != nil {
			continue
		}
		y.katalog[rec.ID] = append([]uint32(nil), rec.Dugumler...)
		y.shardHaritasi[shardID(rec.ID)] = append([]uint32(nil), rec.Dugumler...)
	}
	return tarayici.Err()
}

func (y *ShardYerlesim) idKilidi(id uint64) *sync.Mutex {
	y.kilitMu.Lock()
	defer y.kilitMu.Unlock()

	m, ok := y.idKilit[id]
	if !ok {
		m = &sync.Mutex{}
		y.idKilit[id] = m
	}
	return m
}

func (y *ShardYerlesim) adayDugumler(id uint64) []uint32 {
	uyeler := y.kume.CanliUyeler()
	if len(uyeler) == 0 {
		return nil
	}

	ids := make([]uint32, 0, len(uyeler))
	for _, u := range uyeler {
		if u.ID != 0 {
			ids = append(ids, u.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	// Sabit shard numarasi, sirali canli uyeler uzerinde donusumlu dagitilir.
	// Uyelik degisirse yeni kayitlar yeni listeyi kullanir; eski kayitlar katalogdan okunur.
	baslangic := int(shardID(id) % uint64(len(ids)))

	sirali := make([]uint32, len(ids))
	for i := 0; i < len(ids); i++ {
		sirali[i] = ids[(baslangic+i)%len(ids)]
	}
	return sirali
}

func (y *ShardYerlesim) Ekle(ctx context.Context, id uint64, metin string, v []byte) error {
	kilit := y.idKilidi(id)
	kilit.Lock()
	defer kilit.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	y.mu.RLock()
	_, varMi := y.katalog[id]
	y.mu.RUnlock()
	if varMi {
		return ErrVar
	}

	adaylar := y.adayDugumler(id)
	if len(adaylar) < y.kopya {
		return ErrYetersizKopya
	}

	type yazimSonuc struct {
		dugumID uint32
		ok      bool
	}

	sonucCh := make(chan yazimSonuc, len(adaylar))
	var wg sync.WaitGroup

	dene := func(dugumID uint32) {
		wg.Add(1)
		go func(dID uint32) {
			defer wg.Done()

			reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()

			istemci, err := y.kume.Istemci(dID)
			if err != nil {
				sonucCh <- yazimSonuc{ok: false}
				return
			}
			if istemci == nil {
				sonucCh <- yazimSonuc{dugumID: dID, ok: false}
				return
			}

			_, err = istemci.Kaydet(reqCtx, &kumepb.KaydetIstek{Id: id, Metin: metin, Vektor: v})
			if err != nil {
				sonucCh <- yazimSonuc{dugumID: dID, ok: false}
				return
			}
			sonucCh <- yazimSonuc{dugumID: dID, ok: true}
		}(dugumID)
	}

	hedef := y.kopya
	idx := 0
	baslatilan := 0
	for ; idx < len(adaylar) && baslatilan < hedef; idx++ {
		dene(adaylar[idx])
		baslatilan++
	}

	basarili := make([]uint32, 0, y.kopya)
	tamamlanan := 0

	for len(basarili) < y.kopya && tamamlanan < baslatilan {
		select {
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		case res := <-sonucCh:
			tamamlanan++
			if res.ok {
				basarili = append(basarili, res.dugumID)
			} else if idx < len(adaylar) {
				dene(adaylar[idx])
				baslatilan++
				idx++
			}
		}
	}

	wg.Wait()
	close(sonucCh)
	for res := range sonucCh {
		if res.ok && len(basarili) < y.kopya {
			basarili = append(basarili, res.dugumID)
		}
	}

	if len(basarili) < y.kopya {
		return ErrYetersizKopya
	}

	return y.katalogaEkleVeFsync(id, basarili)
}

func (y *ShardYerlesim) katalogaEkleVeFsync(id uint64, dugumler []uint32) error {
	y.mu.Lock()
	defer y.mu.Unlock()

	if _, varMi := y.katalog[id]; varMi {
		return ErrVar
	}

	rec := katalogKayit{
		ID:       id,
		Shard:    shardID(id),
		Dugumler: append([]uint32(nil), dugumler...),
	}
	satir, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	satir = append(satir, '\n')

	if _, err := y.logDosya.Write(satir); err != nil {
		return err
	}
	if err := y.logDosya.Sync(); err != nil {
		return err
	}

	y.katalog[id] = append([]uint32(nil), dugumler...)
	y.shardHaritasi[shardID(id)] = append([]uint32(nil), dugumler...)
	return nil
}

func (y *ShardYerlesim) Getir(ctx context.Context, id uint64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	y.mu.RLock()
	dugumler, ok := y.katalog[id]
	y.mu.RUnlock()
	if !ok {
		return "", ErrBulunamadi
	}

	canliMap := make(map[uint32]bool)
	for _, u := range y.kume.CanliUyeler() {
		canliMap[u.ID] = true
	}

	sira := make([]uint32, 0, len(dugumler))
	for _, d := range dugumler {
		if canliMap[d] {
			sira = append(sira, d)
		}
	}
	for _, d := range dugumler {
		if !canliMap[d] {
			sira = append(sira, d)
		}
	}

	for _, d := range sira {
		reqCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		istemci, err := y.kume.Istemci(d)
		if err != nil || istemci == nil {
			cancel()
			continue
		}
		g, err := istemci.Getir(reqCtx, &kumepb.GetirIstek{Id: id})
		cancel()
		if err != nil || g == nil || !g.Bulundu {
			continue
		}
		return g.Metin, nil
	}

	return "", ErrErisilemez
}

func (y *ShardYerlesim) Sor(ctx context.Context, v []byte, k int) ([]vektor.Sonuc, int, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, 0, err
	}

	uyeler := y.kume.CanliUyeler()
	sorgulanan := len(uyeler)
	if sorgulanan == 0 {
		return nil, 0, 0, nil
	}

	type dugumSonuc struct {
		ok       bool
		sonuclar []vektor.Sonuc
	}

	sonucCh := make(chan dugumSonuc, sorgulanan)
	var wg sync.WaitGroup

	for _, u := range uyeler {
		wg.Add(1)
		go func(dugumID uint32) {
			defer wg.Done()
			reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			istemci, err := y.kume.Istemci(dugumID)
			if err != nil || istemci == nil {
				sonucCh <- dugumSonuc{ok: false}
				return
			}
			a, err := istemci.Ara(reqCtx, &kumepb.AraIstek{Vektor: v, K: uint32(k)})
			if err != nil || a == nil {
				sonucCh <- dugumSonuc{ok: false}
				return
			}
			var sonuclar []vektor.Sonuc
			for _, s := range a.Sonuclar {
				sonuclar = append(sonuclar, vektor.Sonuc{ID: s.Id, Skor: s.Skor, Metin: s.Metin})
			}
			sonucCh <- dugumSonuc{ok: true, sonuclar: sonuclar}
		}(u.ID)
	}

	wg.Wait()
	close(sonucCh)

	cevapVeren := 0
	enIyi := make(map[uint64]vektor.Sonuc)

	y.mu.RLock()
	for cep := range sonucCh {
		if !cep.ok {
			continue
		}
		cevapVeren++
		for _, item := range cep.sonuclar {
			if _, katalogda := y.katalog[item.ID]; !katalogda {
				continue
			}
			if mevcut, varMi := enIyi[item.ID]; !varMi || item.Skor > mevcut.Skor {
				enIyi[item.ID] = item
			}
		}
	}
	y.mu.RUnlock()

	birlesik := make([]vektor.Sonuc, 0, len(enIyi))
	for _, item := range enIyi {
		birlesik = append(birlesik, item)
	}

	sort.Slice(birlesik, func(i, j int) bool { return birlesik[i].ID < birlesik[j].ID })
	return vektor.EnIyiK(birlesik, k), cevapVeren, sorgulanan, nil
}

func (y *ShardYerlesim) Toplam() int {
	y.mu.RLock()
	defer y.mu.RUnlock()
	return len(y.katalog)
}
