package main

import "fmt"

/**
 * adder membuat dan mengembalikan sebuah closure yang menyimpan akumulasi nilai sum
 * secara persisten di antara setiap pemanggilan fungsi.
 */
func adder() func(int) int {
	sum := 0

	// Fungsi anonim ini mempertahankan referensi ke variabel sum di luar ruang lingkupnya (closure).
	return func(amount int) int {
		sum += amount

		return sum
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
func testClosures(bills []emailBill) {
	defer fmt.Println("====================================")

	// Setiap pemanggilan adder() menghasilkan state sum yang terisolasi satu sama lain.
	countAdder, costAdder := adder(), adder()

	for _, bill := range bills {
		fmt.Printf("You've sent %d emails and it has cost you %d cents\n", countAdder(1), costAdder(bill.costInPennies))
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
