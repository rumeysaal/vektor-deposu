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
	"golang.org/x/sys/unix"
	"math"
	"os"
	"sync"
	"vektordeposu/vektor"
)

type DiskDepo struct {
	klasor      string
	vektorDosya *os.File
	mmap        []byte
	mu          sync.RWMutex
	// TODO: açık dosyalar, id → ofset haritası, mmap edilmiş bölge, kilitler...
}

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	// TODO
	return nil, ErrYapilmadi
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	// TODO
	return ErrYapilmadi
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// TODO: id → ofset haritasından metin.dat'taki yeri bulunuz (pread kullanılabilir).
	return "", false, ErrYapilmadi
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	if len(sorgu) != vektor.Boyut {
		return nil, vektor.ErrBoyut
	}

	if k <= 0 {
		return nil, nil
	}

	d.mu.RLock()
alan, err := vektorEsle(d.vektorDosya)
d.mu.RUnlock()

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

		if bulundu {
			sonuclar[i].Metin = metin
		}
	}

	return sonuclar, nil
}

func (d *DiskDepo) Sayi() int {
	// TODO
	return 0
}

func (d *DiskDepo) Kapat() error {
	// TODO: munmap, close
	return nil
}

const vektorKayitBoyutu = 1544

// Vektör dosyasını belleğe eşler.
func vektorEsle(dosya *os.File) ([]byte, error) {
	bilgi, err := dosya.Stat()
	if err != nil {
		return nil, err
	}

	boyut := bilgi.Size()

	if boyut == 0 {
		return nil, nil
	}

	return unix.Mmap(
		int(dosya.Fd()),
		0,
		int(boyut),
		unix.PROT_READ,
		unix.MAP_SHARED,
	)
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
