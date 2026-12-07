package main

import "fmt"

/**
 * adder membuat dan mengembalikan sebuah closure yang menyimpan akumulasi nilai totalAkumulasi
 * secara persisten di antara setiap pemanggilan fungsi.
 */
func adder() func(int) int {
	totalAkumulasi := 0

	// Fungsi anonim ini mempertahankan referensi ke variabel totalAkumulasi di luar ruang lingkupnya (closure).
	return func(jumlahTambahan int) int {
		totalAkumulasi += jumlahTambahan

		return totalAkumulasi
	}
}

/**
 * emailBill merepresentasikan tagihan satu email dalam satuan sen.
 */
type emailBill struct {
	costInPennies int
}

/**
 * testClosures menggunakan dua closure terpisah dari adder untuk melacak jumlah
 * email terkirim serta akumulasi biayanya secara independen.
 */
func testClosures(daftarTagihan []emailBill) {
	defer fmt.Println("====================================")

	// Setiap pemanggilan adder() menghasilkan state totalAkumulasi yang terisolasi satu sama lain.
	penambahJumlah, penambahBiaya := adder(), adder()

	for _, tagihan := range daftarTagihan {
		fmt.Printf("You've sent %d emails and it has cost you %d cents\n", penambahJumlah(1), penambahBiaya(tagihan.costInPennies))
	}
}

/**
 * runClosuresExercise menjalankan latihan closure pada beberapa batch tagihan email.
 */
func runClosuresExercise() {
	testClosures([]emailBill{
		{45},
		{32},
		{43},
		{12},
		{34},
		{54},
	})

	testClosures([]emailBill{
		{12},
		{12},
		{976},
		{12},
		{543},
	})

	testClosures([]emailBill{
		{743},
		{13},
		{8},
	})
}
