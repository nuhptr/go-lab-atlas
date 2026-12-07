package main

import "fmt"

const (
	pesanPercobaanPertama = "click here to sign up"
	pesanPercobaanKedua   = "pretty please click here"
	pesanPercobaanKetiga  = "we beg you to sign up"
)

/**
 * getArrayMessageWithRetries mengembalikan array berukuran tetap yang berisi
 * tiga pesan percobaan ulang (retry) untuk dikirim ke pengguna.
 * Konsep Go: array berukuran tetap ([3]string) sebagai tipe nilai.
 */
func getArrayMessageWithRetries() [3]string {
	// Mengembalikan literal array dengan panjang pasti 3 elemen string.
	return [3]string{
		pesanPercobaanPertama,
		pesanPercobaanKedua,
		pesanPercobaanKetiga,
	}
}

/**
 * sendArrayMessage mensimulasikan pengiriman pesan berulang ke penerima
 * hingga penerima merespons pada indeks tertentu atau seluruh percobaan gagal.
 * Konsep Go: iterasi array dengan len() dan kontrol alur break.
 */
func sendArrayMessage(namaPenerima string, indeksRespons int) {
	fmt.Printf("sending to %v...", namaPenerima)
	fmt.Println()

	// Mengambil array pesan percobaan ulang berukuran tetap.
	daftarPesan := getArrayMessageWithRetries()

	for indeks := 0; indeks < len(daftarPesan); indeks++ {
		teksPesan := daftarPesan[indeks]
		fmt.Printf(`sending: "%v"`, teksPesan)
		fmt.Println()

		// Jika indeks saat ini cocok dengan titik respons, hentikan pengiriman.
		if indeks == indeksRespons {
			fmt.Println("they responded!")
			break
		}

		// Jika sudah mencapai pesan terakhir tanpa respons, tandai gagal total.
		if indeks == len(daftarPesan)-1 {
			fmt.Println("complete failure")
		}
	}
}

/**
 * runArraysExercise menjalankan skenario pengujian array berukuran tetap
 * dengan berbagai indeks respons penerima.
 */
func runArraysExercise() {
	sendArrayMessage("Bob", 0)
	sendArrayMessage("Alice", 1)
	sendArrayMessage("Mangalam", 2)
	sendArrayMessage("Ozgur", 3)
}
