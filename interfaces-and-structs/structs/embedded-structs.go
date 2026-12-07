package main

import "fmt"

/**
 * messageSender merepresentasikan pengirim pesan yang memiliki batas laju pengiriman
 * sekaligus menanamkan struct embeddedUser secara langsung.
 * Konsep Go: embedded struct (composition) sehingga field embeddedUser dipromosikan ke level atas.
 */
type messageSender struct {
	rateLimit int
	embeddedUser
}

/**
 * embeddedUser menyimpan informasi nama dan nomor telepon pengguna yang dapat
 * ditanamkan ke dalam struct lain.
 * Konsep Go: komposisi struct sebagai alternatif inheritance di Go.
 */
type embeddedUser struct {
	name   string
	number int
}

/**
 * testEmbeddedSender menampilkan data pengirim dengan mengakses field hasil promosi
 * dari embedded struct secara langsung.
 * Konsep Go: promoted fields (profilPengirim.name dan profilPengirim.number).
 */
func testEmbeddedSender(profilPengirim messageSender) {
	// Field name dan number dapat diakses langsung dari messageSender berkat struct embedding.
	fmt.Println("Sender name:", profilPengirim.name)
	fmt.Println("Sender number:", profilPengirim.number)
	fmt.Println("Sender rateLimit:", profilPengirim.rateLimit)
	fmt.Println("====================================")
}

/**
 * runEmbeddedStructsExercise menjalankan latihan embedded struct untuk
 * memperlihatkan cara inisialisasi dan akses promoted fields.
 */
func runEmbeddedStructsExercise() {
	// Saat inisialisasi literal, embedded struct tetap diisi menggunakan nama tipenya.
	testEmbeddedSender(messageSender{
		rateLimit: 10000,
		embeddedUser: embeddedUser{
			name:   "Deborah",
			number: 18055558790,
		},
	})
	testEmbeddedSender(messageSender{
		rateLimit: 5000,
		embeddedUser: embeddedUser{
			name:   "Sarah",
			number: 19055558790,
		},
	})
	testEmbeddedSender(messageSender{
		rateLimit: 1000,
		embeddedUser: embeddedUser{
			name:   "Sally",
			number: 19055558790,
		},
	})
}
