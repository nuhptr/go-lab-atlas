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
func (surelSaatIni *email) setMessage(pesanBaru string) {
	// Go melakukan dereference otomatis pada struct pointer saat mengakses field.
	surelSaatIni.message = pesanBaru
}

/**
 * print menampilkan seluruh field struct email ke output standar tanpa mengubah datanya.
 * Konsep Go: value receiver (email) cocok untuk operasi baca saja (read-only).
 */
func (surelSaatIni email) print() {
	fmt.Println("message:", surelSaatIni.message)
	fmt.Println("fromAddress:", surelSaatIni.fromAddress)
	fmt.Println("toAddress:", surelSaatIni.toAddress)
}

/**
 * testEmailPointerReceiver menampilkan isi email sebelum dan sesudah pemanggilan
 * setMessage untuk membuktikan mutasi field melalui pointer receiver.
 */
func testEmailPointerReceiver(surelSaatIni *email, pesanBaru string) {
	fmt.Println("-- before --")
	surelSaatIni.print()
	fmt.Println("-- end before --")

	// Memanggil method pointer receiver untuk mengganti isi draft pesan.
	surelSaatIni.setMessage(pesanBaru)

	fmt.Println("-- after --")
	surelSaatIni.print()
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
