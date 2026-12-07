package main

import "fmt"

/**
 * basicMessageToSend merepresentasikan struktur data pesan sederhana
 * yang menyimpan nomor telepon tujuan dan isi teks pesan.
 * Konsep Go: deklarasi struct dasar untuk mengelompokkan beberapa field terkait.
 */
type basicMessageToSend struct {
	phoneNumber int
	message     string
}

/**
 * testBasicMessage menampilkan simulasi pengiriman pesan berdasarkan
 * data struct basicMessageToSend yang diberikan.
 * Konsep Go: melewatkan struct sebagai parameter fungsi (pass by value).
 */
func testBasicMessage(messagePayload basicMessageToSend) {
	// Mengakses field struct menggunakan operator titik (dot notation).
	fmt.Printf("Sending message: '%s' to: %v\n", messagePayload.message, messagePayload.phoneNumber)
	fmt.Println("====================================")
}

/**
 * runStructsIntroExercise menjalankan latihan pengenalan struct dasar
 * dengan beberapa contoh pesan yang diinisialisasi menggunakan struct literal.
 */
func runStructsIntroExercise() {
	// Menginisialisasi struct menggunakan named fields agar kode lebih eksplisit dan aman.
	testBasicMessage(basicMessageToSend{
		phoneNumber: 148255510981,
		message:     "Thanks for signing up",
	})
	testBasicMessage(basicMessageToSend{
		phoneNumber: 148255510982,
		message:     "Love to have you aboard!",
	})
	testBasicMessage(basicMessageToSend{
		phoneNumber: 148255510983,
		message:     "We're so excited to have you",
	})
}
