package main

import "fmt"

/**
 * email merepresentasikan pesan surel beserta alamat pengirim dan penerima.
 * Konsep Go: struct yang memiliki kombinasi method pointer receiver dan value receiver.
 */
type email struct {
	message     string
	fromAddress string
	toAddress   string
}

/**
 * setMessage memperbarui isi pesan pada instance email asli secara langsung.
 * Konsep Go: pointer receiver (*email) diperlukan agar perubahan field bertahan setelah method selesai.
 */
func (currentEmail *email) setMessage(newMessage string) {
	// Go melakukan dereference otomatis pada struct pointer saat mengakses field.
	currentEmail.message = newMessage
}

/**
 * print menampilkan seluruh field struct email ke output standar tanpa mengubah datanya.
 * Konsep Go: value receiver (email) cocok untuk operasi baca saja (read-only).
 */
func (currentEmail email) print() {
	fmt.Println("message:", currentEmail.message)
	fmt.Println("fromAddress:", currentEmail.fromAddress)
	fmt.Println("toAddress:", currentEmail.toAddress)
}

/**
 * testEmailPointerReceiver menampilkan isi email sebelum dan sesudah pemanggilan
 * setMessage untuk membuktikan mutasi field melalui pointer receiver.
 */
func testEmailPointerReceiver(currentEmail *email, newMessage string) {
	fmt.Println("-- before --")
	currentEmail.print()
	fmt.Println("-- end before --")

	// Memanggil method pointer receiver untuk mengganti isi draft pesan.
	currentEmail.setMessage(newMessage)

	fmt.Println("-- after --")
	currentEmail.print()
	fmt.Println("-- end after --")
	fmt.Println("==========================")
}

/**
 * runPointerReceiverExercise menjalankan dua kasus uji pembaruan draft email
 * menggunakan method dengan pointer receiver.
 */
func runPointerReceiverExercise() {
	testEmailPointerReceiver(&email{
		message:     "this is my first draft",
		fromAddress: "sandra@mailio-test.com",
		toAddress:   "bullock@mailio-test.com",
	}, "this is my second draft")

	testEmailPointerReceiver(&email{
		message:     "this is my third draft",
		fromAddress: "sandra@mailio-test.com",
		toAddress:   "bullock@mailio-test.com",
	}, "this is my fourth draft")
}
