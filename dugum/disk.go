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
	"math"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sys/unix"
	"vektordeposu/vektor"
)

const (
	vektorKayitBoyutu = 8 + vektor.Bayt
	metinBaslikBayt   = 16
	maxMetinUzunluk   = 1 << 24
)

type metinKonum struct {
	ofset   int64
	uzunluk uint32
}

type DiskDepo struct {
	klasor      string
	mu          sync.RWMutex
	aramaMu     sync.RWMutex // Kapat, devam eden aramaları bekler.
	metinDosya  *os.File
	vektorDosya *os.File
	metinBoyut  int64
	vektorBoyut int64
	mmapVeri    []byte // Açılıştaki, henüz bir aramanın devralmadığı eşleme.
	indeks      map[uint64]metinKonum
	yazmaHatasi error
}

// AcDiskDepo dosyaları açar, kurtarır ve ilk mmap eşlemesini kurar.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return nil, err
	}
	metinDosya, err := os.OpenFile(filepath.Join(klasor, "metin.dat"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	vektorDosya, err := os.OpenFile(filepath.Join(klasor, "vektor.dat"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		_ = metinDosya.Close()
		return nil, err
	}

	d := &DiskDepo{
		klasor:      klasor,
		metinDosya:  metinDosya,
		vektorDosya: vektorDosya,
		indeks:      make(map[uint64]metinKonum),
	}
	if err := d.kurtarVeYukle(); err != nil {
		_ = d.Kapat()
		return nil, err
	}
	d.mmapVeri, err = vektorEsle(d.vektorDosya, d.vektorBoyut)
	if err != nil {
		_ = d.Kapat()
		return nil, err
	}
	return d, nil
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.metinDosya == nil || d.vektorDosya == nil {
		return os.ErrClosed
	}
	if _, varMi := d.indeks[id]; varMi {
		return nil
	}
	if d.yazmaHatasi != nil {
		return d.yazmaHatasi
	}
	if len(v) != vektor.Bayt {
		return vektor.ErrBoyut
	}
	if len(metin) > maxMetinUzunluk {
		return fmt.Errorf("metin çok uzun: %d bayt", len(metin))
	}

	// 1. metin.dat -> fsync
	metinBayt := []byte(metin)
	uzunluk := uint32(len(metinBayt))
	kayitM := make([]byte, metinBaslikBayt+len(metinBayt))
	binary.LittleEndian.PutUint64(kayitM[:8], id)
	binary.LittleEndian.PutUint32(kayitM[8:12], uzunluk)
	binary.LittleEndian.PutUint32(kayitM[12:16], crc32.ChecksumIEEE(metinBayt))
	copy(kayitM[metinBaslikBayt:], metinBayt)

	ofsetM := d.metinBoyut
	if _, err := d.metinDosya.WriteAt(kayitM, ofsetM); err != nil {
		return d.kaydiGeriAl(err)
	}
	if err := d.metinDosya.Sync(); err != nil {
		return d.kaydiGeriAl(err)
	}

	// 2. vektor.dat -> fsync
	kayitV := make([]byte, vektorKayitBoyutu)
	binary.LittleEndian.PutUint64(kayitV[:8], id)
	copy(kayitV[8:], v)
	if _, err := d.vektorDosya.WriteAt(kayitV, d.vektorBoyut); err != nil {
		return d.kaydiGeriAl(err)
	}
	if err := d.vektorDosya.Sync(); err != nil {
		return d.kaydiGeriAl(err)
	}

	// 3. İki dosya da kalıcı olduktan sonra kaydı görünür yap.
	d.metinBoyut += int64(len(kayitM))
	d.vektorBoyut += vektorKayitBoyutu
	d.indeks[id] = metinKonum{ofset: ofsetM, uzunluk: uzunluk}
	return nil
}

// Yazma hatasında yalnızca henüz onaylanmamış son kayıt geri alınır.
// mu kilidi alınmış olmalıdır; eski mmap bölgeleri bu boyutların dışına çıkmaz.
func (d *DiskDepo) kaydiGeriAl(neden error) error {
	err := errors.Join(
		d.vektorDosya.Truncate(d.vektorBoyut),
		d.vektorDosya.Sync(),
		d.metinDosya.Truncate(d.metinBoyut),
		d.metinDosya.Sync(),
	)
	if err != nil {
		d.yazmaHatasi = fmt.Errorf("kayıt geri alınamadı; depo yeniden açılmalı: %w", err)
		return errors.Join(neden, d.yazmaHatasi)
	}
	return neden
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.metinDosya == nil {
		return "", false, os.ErrClosed
	}
	konum, ok := d.indeks[id]
	if !ok {
		return "", false, nil
	}
	buf := make([]byte, konum.uzunluk)
	if _, err := d.metinDosya.ReadAt(buf, konum.ofset+metinBaslikBayt); err != nil {
		return "", false, err
	}
	return string(buf), true, nil
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	if len(sorgu) != vektor.Boyut {
		return nil, vektor.ErrBoyut
	}
	if k <= 0 {
		return nil, nil
	}

	d.aramaMu.RLock()
	defer d.aramaMu.RUnlock()

	// Yalnızca onaylanmış dosya boyutunu eşle. Tarama sırasında mu tutulmaz.
	alan, err := d.aramaAlani()
	if err != nil {
		return nil, err
	}
	if len(alan) > 0 {
		defer unix.Munmap(alan)
	}

	sonuclar := vektorTara(alan, sorgu, k)
	for i := range sonuclar {
		metin, bulundu, err := d.Getir(sonuclar[i].ID)
		if err != nil {
			return nil, err
		}
		if !bulundu {
			return nil, fmt.Errorf("vektörün metni bulunamadı: %d", sonuclar[i].ID)
		}
		sonuclar[i].Metin = metin
	}
	return sonuclar, nil
}

// Her arama kendi eşlemesini kullanır. İlk arama uygun boyuttaki açılış
// eşlemesini devralabilir; sonraki aramalar güncel boyutu yeniden eşler.
func (d *DiskDepo) aramaAlani() ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.vektorDosya == nil {
		return nil, os.ErrClosed
	}
	if len(d.mmapVeri) > 0 {
		if int64(len(d.mmapVeri)) == d.vektorBoyut {
			alan := d.mmapVeri
			d.mmapVeri = nil
			return alan, nil
		}
		if err := unix.Munmap(d.mmapVeri); err != nil {
			return nil, err
		}
		d.mmapVeri = nil
	}
	return vektorEsle(d.vektorDosya, d.vektorBoyut)
}

func (d *DiskDepo) Sayi() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.indeks)
}

func (d *DiskDepo) Kapat() error {
	d.aramaMu.Lock()
	defer d.aramaMu.Unlock()
	d.mu.Lock()
	defer d.mu.Unlock()

	var hata error
	if len(d.mmapVeri) > 0 {
		hata = errors.Join(hata, unix.Munmap(d.mmapVeri))
		d.mmapVeri = nil
	}
	if d.vektorDosya != nil {
		hata = errors.Join(hata, d.vektorDosya.Close())
		d.vektorDosya = nil
	}
	if d.metinDosya != nil {
		hata = errors.Join(hata, d.metinDosya.Close())
		d.metinDosya = nil
	}
	return hata
}

// Sona ekleme sırası nedeniyle iki dosyada aynı sırayla aynı id'ler bulunur.
// CRC'si doğru metin ve tam vektörden oluşan ortak öneki koru; yarım kalmış
// veya eşleşmeyen son kısmı her iki dosyadan kes.
func (d *DiskDepo) kurtarVeYukle() error {
	bilgiM, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}
	bilgiV, err := d.vektorDosya.Stat()
	if err != nil {
		return err
	}
	boyutM, boyutV := bilgiM.Size(), bilgiV.Size()

	var ofsetM, ofsetV int64
	var baslik [metinBaslikBayt]byte
	var idBayt [8]byte
	for boyutM-ofsetM >= metinBaslikBayt && boyutV-ofsetV >= vektorKayitBoyutu {
		if _, err := d.metinDosya.ReadAt(baslik[:], ofsetM); err != nil {
			return err
		}
		id := binary.LittleEndian.Uint64(baslik[:8])
		uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
		beklenenCRC := binary.LittleEndian.Uint32(baslik[12:16])
		if uzunluk > maxMetinUzunluk || int64(uzunluk) > boyutM-ofsetM-metinBaslikBayt {
			break
		}
		metinBayt := make([]byte, uzunluk)
		if _, err := d.metinDosya.ReadAt(metinBayt, ofsetM+metinBaslikBayt); err != nil {
			return err
		}
		if crc32.ChecksumIEEE(metinBayt) != beklenenCRC {
			break
		}
		if _, err := d.vektorDosya.ReadAt(idBayt[:], ofsetV); err != nil {
			return err
		}
		if binary.LittleEndian.Uint64(idBayt[:]) != id {
			break
		}
		if _, tekrar := d.indeks[id]; tekrar {
			break
		}

		d.indeks[id] = metinKonum{ofset: ofsetM, uzunluk: uzunluk}
		ofsetM += metinBaslikBayt + int64(uzunluk)
		ofsetV += vektorKayitBoyutu
	}
	if ofsetV != boyutV {
		if err := d.vektorDosya.Truncate(ofsetV); err != nil {
			return err
		}
		if err := d.vektorDosya.Sync(); err != nil {
			return err
		}
	}
	if ofsetM != boyutM {
		if err := d.metinDosya.Truncate(ofsetM); err != nil {
			return err
		}
		if err := d.metinDosya.Sync(); err != nil {
			return err
		}
	}
	d.metinBoyut, d.vektorBoyut = ofsetM, ofsetV
	return nil
}

// Vektör dosyasının onaylanmış bölümünü salt okunur eşler.
func vektorEsle(dosya *os.File, boyut int64) ([]byte, error) {
	if boyut == 0 {
		return nil, nil
	}
	if boyut < 0 || int64(int(boyut)) != boyut || boyut%vektorKayitBoyutu != 0 {
		return nil, fmt.Errorf("geçersiz vektör dosyası boyutu: %d", boyut)
	}
	return unix.Mmap(int(dosya.Fd()), 0, int(boyut), unix.PROT_READ, unix.MAP_SHARED)
}

func vektorTara(alan []byte, sorgu []float32, k int) []vektor.Sonuc {
	if k <= 0 {
		return nil
	}

	sonuclar := make([]vektor.Sonuc, 0, len(alan)/vektorKayitBoyutu)
	var v [vektor.Boyut]float32

	for offset := 0; offset+vektorKayitBoyutu <= len(alan); offset += vektorKayitBoyutu {
		id := binary.LittleEndian.Uint64(alan[offset : offset+8])

		for i := 0; i < vektor.Boyut; i++ {
			baslangic := offset + 8 + i*4
			bitler := binary.LittleEndian.Uint32(alan[baslangic : baslangic+4])
			v[i] = math.Float32frombits(bitler)
		}

		skor := vektor.IcCarpim(sorgu, v[:])

		sonuclar = append(sonuclar, vektor.Sonuc{
			ID:   id,
			Skor: skor,
		})
	}

	return vektor.EnIyiK(sonuclar, k)
}
