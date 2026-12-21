package main

import (
    "bufio"
    "encoding/binary"
    "flag"
    "fmt"
    "hash/crc32"
    "log"
    "math"
    "math/rand/v2"
    "os"
    "path/filepath"

    "vektordeposu/vektor"
)

func kontrol(err error) {
    if err != nil {
        log.Fatal(err)
    }
}

func main() {
    n := flag.Int("n", 1000000, "Kayit sayisi")
    klasor := flag.String("klasor", "t5-veri", "Veri klasoru")
    flag.Parse()

    kontrol(os.Mkdir(*klasor, 0755))

    mf, err := os.Create(filepath.Join(*klasor, "metin.dat"))
    kontrol(err)
    defer mf.Close()

    vf, err := os.Create(filepath.Join(*klasor, "vektor.dat"))
    kontrol(err)
    defer vf.Close()

    mw := bufio.NewWriterSize(mf, 1024*1024)
    vw := bufio.NewWriterSize(vf, 1024*1024)

    rng := rand.New(rand.NewPCG(1, 2))

    for i := 1; i <= *n; i++ {
        id := uint64(i)
        metin := []byte(fmt.Sprintf("T5 kaydi %d", i))

        var baslik [16]byte
        binary.LittleEndian.PutUint64(baslik[:8], id)
        binary.LittleEndian.PutUint32(baslik[8:12], uint32(len(metin)))
        binary.LittleEndian.PutUint32(baslik[12:], crc32.ChecksumIEEE(metin))

        _, err = mw.Write(baslik[:])
        kontrol(err)
        _, err = mw.Write(metin)
        kontrol(err)

        v := make([]float32, vektor.Boyut)
        var toplam float64

        for j := range v {
            v[j] = rng.Float32()*2 - 1
            toplam += float64(v[j])*float64(v[j])
        }

        norm := float32(math.Sqrt(toplam))
        for j := range v {
            v[j] /= norm
        }

        var idBayt [8]byte
        binary.LittleEndian.PutUint64(idBayt[:], id)

        _, err = vw.Write(idBayt[:])
        kontrol(err)
        _, err = vw.Write(vektor.Kodla(v))
        kontrol(err)
    }

    kontrol(mw.Flush())
    kontrol(vw.Flush())
    kontrol(mf.Sync())
    kontrol(vf.Sync())

    fmt.Printf("%d kayit olusturuldu.\n", *n)
}
