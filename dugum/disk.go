package dugum

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//  2. vektor.dat sonuna ekleyiniz → fsync
//  3. Ancak bundan sonra nil döndürünüz.
//
//	Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"golang.org/x/sys/unix"
	
	"vektordeposu/vektor" // Sonuc
)
const (
	vektorBoyutBayt = 384 * 4             // 1536 bayt
	vektorKayitBayt = 8 + vektorBoyutBayt // 1544 bayt: [id: uint64][384 x float32]
	metinBaslikBayt = 8 + 4 + 4           // 16 bayt: [id: uint64][uzunluk: uint32][crc32: uint32]
	maxMetinUzunluk = 1 << 24
)

type metinKonum struct {
	ofset   int64
	uzunluk uint32
}
	type DiskDepo struct {
	klasor string
	mu          sync.RWMutex
	metinDosya  *os.File
	vektorDosya *os.File
	metinBoyut  int64
	vektorBoyut int64
	mmapVeri    []byte
	indeks      map[uint64]metinKonum
	sirali      []uint64
	indeksV     map[uint64]int
	
	
	
	
	
	
	// TODO: açık dosyalar, id → ofset haritası, mmap edilmiş bölge, kilitler...
}

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	// TODO
    if err := os.MkdirAll(klasor, 0o755); err != nil {
		return nil, fmt.Errorf("veri klasoru olusturulamadi: %w", err)
	}
	metinDosya, err := os.OpenFile(filepath.Join(klasor, "metin.dat"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("metin.dat acilamadi: %w", err)
	}
	vektorDosya, err := os.OpenFile(filepath.Join(klasor, "vektor.dat"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		_ = metinDosya.Close()
		return nil, fmt.Errorf("vektor.dat acilamadi: %w", err)
	}

	d := &DiskDepo{
		klasor:      klasor,
		metinDosya:  metinDosya,
		vektorDosya: vektorDosya,
		indeks:      make(map[uint64]metinKonum),
		indeksV:     make(map[uint64]int),
	}
	if err := d.kurtarVeYukle(); err != nil {
		_ = d.Kapat()
		return nil, err
	}
	if err := d.yenidenMmap(); err != nil {
		_ = d.Kapat()
		return nil, err
	}
	return d, nil
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	// TODO
	if len(v) != vektorBoyutBayt {
		return fmt.Errorf("gecersiz vektor boyutu: %d", len(v))
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, varMi := d.indeks[id]; varMi {
		return nil
	}

	// 1. metin.dat -> fsync
	metinBayt := []byte(metin)
	uzunluk := uint32(len(metinBayt))
	crc := crc32.ChecksumIEEE(metinBayt)

	kayitM := make([]byte, metinBaslikBayt+len(metinBayt))
	binary.LittleEndian.PutUint64(kayitM[0:8], id)
	binary.LittleEndian.PutUint32(kayitM[8:12], uzunluk)
	binary.LittleEndian.PutUint32(kayitM[12:16], crc)
	copy(kayitM[16:], metinBayt)

	ofsetM := d.metinBoyut
	if _, err := d.metinDosya.WriteAt(kayitM, ofsetM); err != nil {
		return err
	}
	if err := d.metinDosya.Sync(); err != nil {
		return err
	}
	d.metinBoyut += int64(len(kayitM))
	d.indeks[id] = metinKonum{ofset: ofsetM, uzunluk: uzunluk}

	// 2. vektor.dat -> fsync
	kayitV := make([]byte, vektorKayitBayt)
	binary.LittleEndian.PutUint64(kayitV[0:8], id)
	copy(kayitV[8:], v)

	ofsetV := d.vektorBoyut
	if _, err := d.vektorDosya.WriteAt(kayitV, ofsetV); err != nil {
		return err
	}
	if err := d.vektorDosya.Sync(); err != nil {
		return err
	}
	d.vektorBoyut += vektorKayitBayt

	if _, varMi := d.indeksV[id]; !varMi {
		d.indeksV[id] = len(d.sirali)
		d.sirali = append(d.sirali, id)
	}
	return d.yenidenMmap()
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// TODO: id → ofset haritasından metin.dat'taki yeri bulunuz (pread kullanılabilir).
	d.mu.RLock()
	konum, ok := d.indeks[id]
	dosya := d.metinDosya
	d.mu.RUnlock()

	if !ok {
		return "", false, nil
	}
	buf := make([]byte, konum.uzunluk)
	n, err := dosya.ReadAt(buf, konum.ofset+metinBaslikBayt)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", false, err
	}
	if n != int(konum.uzunluk) {
		return "", false, io.ErrUnexpectedEOF
	}
	return string(buf), true, nil
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	// TODO
	if k <= 0 {
		return nil, nil
	}
	d.mu.RLock()
	mmapKopya := d.mmapVeri
	kayitSayisi := len(mmapKopya) / vektorKayitBayt
	d.mu.RUnlock()

	if kayitSayisi == 0 {
		return nil, nil
	}

	type aday struct {
		id   uint64
		skor float32
	}
	adaylar := make([]aday, 0, kayitSayisi)
	vektorBuf := make([]float32, 384)

	for i := 0; i < kayitSayisi; i++ {
		baz := i * vektorKayitBayt
		kayit := mmapKopya[baz : baz+vektorKayitBayt]
		id := binary.LittleEndian.Uint64(kayit[0:8])

		d.mu.RLock()
		_, gecerli := d.indeks[id]
		d.mu.RUnlock()
		if !gecerli {
			continue
		}

		for j := 0; j < 384; j++ {
			bas := 8 + j*4
			bits := binary.LittleEndian.Uint32(kayit[bas : bas+4])
			vektorBuf[j] = math.Float32frombits(bits)
		}
		adaylar = append(adaylar, aday{
			id:   id,
			skor: vektor.IcCarpim(sorgu, vektorBuf),
		})
	}

	sort.Slice(adaylar, func(i, j int) bool {
		return adaylar[i].skor > adaylar[j].skor
	})
	if k > len(adaylar) {
		k = len(adaylar)
	}

	sonuclar := make([]vektor.Sonuc, 0, k)
	for i := 0; i < k; i++ {
		metin, ok, err := d.Getir(adaylar[i].id)
		if err != nil || !ok {
			continue
		}
		sonuclar = append(sonuclar, vektor.Sonuc{
			ID:    adaylar[i].id,
			Skor:  adaylar[i].skor,
			Metin: metin,
		})
	}
	return sonuclar, nil
}

func (d *DiskDepo) Sayi() int {
	// TODO
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.indeks)
}

func (d *DiskDepo) Kapat() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	var ilkHata error
	if len(d.mmapVeri) > 0 {
		if err := unix.Munmap(d.mmapVeri); err != nil && ilkHata == nil {
			ilkHata = err
		}
		d.mmapVeri = nil
	}
	if d.vektorDosya != nil {
		if err := d.vektorDosya.Close(); err != nil && ilkHata == nil {
			ilkHata = err
		}
		d.vektorDosya = nil
	}
	if d.metinDosya != nil {
		if err := d.metinDosya.Close(); err != nil && ilkHata == nil {
			ilkHata = err
		}
		d.metinDosya = nil
	}
	return ilkHata
	
}
func (d *DiskDepo) kurtarVeYukle() error {
	infoM, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}
	dosyaBoyutM := infoM.Size()

	var ofset int64
	baslik := make([]byte, metinBaslikBayt)
	for ofset < dosyaBoyutM {
		if dosyaBoyutM-ofset < metinBaslikBayt {
			break
		}
		if _, err := d.metinDosya.ReadAt(baslik, ofset); err != nil {
			break
		}
		id := binary.LittleEndian.Uint64(baslik[0:8])
		uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
		beklenenCRC := binary.LittleEndian.Uint32(baslik[12:16])

		if uzunluk > maxMetinUzunluk || ofset+metinBaslikBayt+int64(uzunluk) > dosyaBoyutM {
			break
		}
		metinBayt := make([]byte, uzunluk)
		if _, err := d.metinDosya.ReadAt(metinBayt, ofset+metinBaslikBayt); err != nil {
			break
		}
		if crc32.ChecksumIEEE(metinBayt) != beklenenCRC {
			break
		}
		d.indeks[id] = metinKonum{ofset: ofset, uzunluk: uzunluk}
		ofset += metinBaslikBayt + int64(uzunluk)
	}
	if ofset != dosyaBoyutM {
		if err := d.metinDosya.Truncate(ofset); err != nil {
			return err
		}
		if err := d.metinDosya.Sync(); err != nil {
			return err
		}
	}
	d.metinBoyut = ofset

	infoV, err := d.vektorDosya.Stat()
	if err != nil {
		return err
	}
	dosyaBoyutV := infoV.Size()
	temizBoyutV := (dosyaBoyutV / vektorKayitBayt) * vektorKayitBayt
	if temizBoyutV != dosyaBoyutV {
		if err := d.vektorDosya.Truncate(temizBoyutV); err != nil {
			return err
		}
		if err := d.vektorDosya.Sync(); err != nil {
			return err
		}
	}
	d.vektorBoyut = temizBoyutV
	return nil
}
func (d *DiskDepo) yenidenMmap() error {
	if len(d.mmapVeri) > 0 {
		if err := unix.Munmap(d.mmapVeri); err != nil {
			return err
		}
		d.mmapVeri = nil
	}
	if d.vektorBoyut == 0 {
		return nil
	}
	veri, err := unix.Mmap(int(d.vektorDosya.Fd()), 0, int(d.vektorBoyut), unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		return err
	}
	d.mmapVeri = veri
	return nil
}

