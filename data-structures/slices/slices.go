package main

import (
	"errors"
	"fmt"
)

const (
	paketGratis = "free"
	paketPro    = "pro"
)

/**
 * getMessageWithRetriesForPlan mengembalikan slice pesan percobaan ulang
 * berdasarkan paket langganan pengguna, atau error jika paket tidak didukung.
 * Konsep Go: membuat slice dari array menggunakan ekspresi slicing ([:], [0:2]).
 */
func getMessageWithRetriesForPlan(paketLangganan string) ([]string, error) {
	semuaPesan := getSliceMessageWithRetries()

	// Paket pro mendapatkan seluruh elemen array sebagai slice.
	if paketLangganan == paketPro {
		return semuaPesan[:], nil
	}

	// Paket gratis hanya mendapatkan dua pesan pertama (indeks 0 dan 1).
	if paketLangganan == paketGratis {
		return semuaPesan[0:2], nil
	}

	// Mengembalikan slice nil dan error jika paket tidak dikenali.
	return nil, errors.New("unsupported plan")
}

/**
 * getSliceMessageWithRetries menyediakan array dasar berisi tiga pesan
 * percobaan ulang yang kemudian di-slice sesuai paket langganan.
 * Konsep Go: backing array sebagai sumber data untuk slice.
 */
func getSliceMessageWithRetries() [3]string {
	return [3]string{
		"click here to sign up",
		"pretty please click here",
		"we beg you to sign up",
	}
}

/**
 * testMessageRetriesForPlan menguji pengambilan slice pesan untuk paket tertentu
 * serta menampilkan proses pengiriman atau pesan error yang terjadi.
 * Konsep Go: defer untuk pemisah output, penanganan error, dan iterasi slice.
 */
func testMessageRetriesForPlan(namaPenerima string, indeksRespons int, paketLangganan string) {
	// Menjamin garis pemisah selalu dicetak saat fungsi selesai dieksekusi.
	defer fmt.Println("=====================================")
	fmt.Printf("sending to %v...", namaPenerima)
	fmt.Println()

	daftarPesan, galatPaket := getMessageWithRetriesForPlan(paketLangganan)
	if galatPaket != nil {
		fmt.Println("Error:", galatPaket)

		return
	}

	for indeks := 0; indeks < len(daftarPesan); indeks++ {
		teksPesan := daftarPesan[indeks]
		fmt.Printf(`sending: "%v"`, teksPesan)
		fmt.Println()

		// Hentikan pengiriman ketika penerima merespons pada indeks yang ditentukan.
		if indeks == indeksRespons {
			fmt.Println("they responded!")
			break
		}

		// Cetak status tanpa respons jika semua pesan pada slice sudah terkirim.
		if indeks == len(daftarPesan)-1 {
			fmt.Println("no response")
		}
	}
}

/**
 * runSlicesExercise menjalankan seluruh kasus uji pembuatan slice dari array
 * untuk paket gratis, pro, dan paket tidak valid.
 */
func runSlicesExercise() {
	testMessageRetriesForPlan("Ozgur", 3, paketGratis)
	testMessageRetriesForPlan("Jeff", 3, paketPro)
	testMessageRetriesForPlan("Sally", 2, paketPro)
	testMessageRetriesForPlan("Sally", 3, "no plan")
}
