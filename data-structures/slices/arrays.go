package main

import "fmt"

const (
	retryFirst  = "click here to sign up"
	retrySecond = "pretty please click here"
	retryThird  = "we beg you to sign up"
)

/**
 * getArrayMessageWithRetries mengembalikan array berukuran tetap yang berisi
 * tiga pesan percobaan ulang (retry) untuk dikirim ke pengguna.
 * Konsep Go: array berukuran tetap ([3]string) sebagai tipe nilai.
 */
func getArrayMessageWithRetries() [3]string {
	// Mengembalikan literal array dengan panjang pasti 3 elemen string.
	return [3]string{
		retryFirst,
		retrySecond,
		retryThird,
	}
}

/**
 * sendArrayMessage mensimulasikan pengiriman pesan berulang ke penerima
 * hingga penerima merespons pada indeks tertentu atau seluruh percobaan gagal.
 * Konsep Go: iterasi array dengan len() dan kontrol alur break.
 */
func sendArrayMessage(recipientName string, doneAtIndex int) {
	fmt.Printf("sending to %v...", recipientName)
	fmt.Println()

	// Mengambil array pesan percobaan ulang berukuran tetap.
	messages := getArrayMessageWithRetries()

	for index := 0; index < len(messages); index++ {
		messageText := messages[index]
		fmt.Printf(`sending: "%v"`, messageText)
		fmt.Println()

		// Jika indeks saat ini cocok dengan titik respons, hentikan pengiriman.
		if index == doneAtIndex {
			fmt.Println("they responded!")
			break
		}

		// Jika sudah mencapai pesan terakhir tanpa respons, tandai gagal total.
		if index == len(messages)-1 {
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
