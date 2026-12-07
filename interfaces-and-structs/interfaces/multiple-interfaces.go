package main

import (
	"fmt"
)

/**
 * cost menghitung biaya pengiriman email berdasarkan panjang isi pesan dan
 * status langganan pengirim.
 * Konsep Go: method untuk memenuhi interface printableExpense.
 */
func (dataEmail printableEmail) cost() float64 {
	// Pengguna yang belum berlangganan dikenakan tarif lebih tinggi per karakter.
	if !dataEmail.isSubscribed {
		return float64(len(dataEmail.body)) * .05
	}

	return float64(len(dataEmail.body)) * .01
}

/**
 * print menampilkan isi pesan email ke layar.
 * Konsep Go: method untuk memenuhi interface messagePrinter pada struct yang sama.
 */
func (dataEmail printableEmail) print() {
	fmt.Println(dataEmail.body)
}

/**
 * printableExpense mendefinisikan kontrak untuk tipe yang dapat menghitung biaya.
 * Konsep Go: interface kecil dan terfokus (Interface Segregation Principle).
 */
type printableExpense interface {
	cost() float64
}

/**
 * messagePrinter mendefinisikan kontrak untuk tipe yang dapat mencetak isi pesan.
 * Konsep Go: satu struct di Go dapat mengimplementasikan banyak interface sekaligus.
 */
type messagePrinter interface {
	print()
}

/**
 * printableEmail menyimpan status langganan dan isi pesan email.
 * Konsep Go: struct tunggal yang memenuhi interface printableExpense dan messagePrinter.
 */
type printableEmail struct {
	isSubscribed bool
	body         string
}

/**
 * printMessage mencetak pesan melalui kontrak interface messagePrinter.
 * Konsep Go: fungsi yang hanya bergantung pada interface pencetakan.
 */
func printMessage(pencetakPesan messagePrinter) {
	pencetakPesan.print()
}

/**
 * testMultipleInterfaces menampilkan biaya pengiriman dan isi pesan menggunakan
 * dua parameter interface terpisah yang dapat diisi oleh satu instance yang sama.
 * Konsep Go: multiple interfaces pada satu tipe konkret.
 */
func testMultipleInterfaces(dataPengeluaran printableExpense, pencetakPesan messagePrinter) {
	fmt.Printf("Printing with cost: $%.2f ...\n", dataPengeluaran.cost())
	printMessage(pencetakPesan)
	fmt.Println("====================================")
}

/**
 * runMultipleInterfacesExercise menjalankan latihan implementasi banyak interface
 * sekaligus pada struct printableEmail.
 */
func runMultipleInterfacesExercise() {
	// Satu nilai printableEmail memenuhi printableExpense sekaligus messagePrinter.
	dataEmail := printableEmail{
		isSubscribed: true,
		body:         "hello there",
	}
	testMultipleInterfaces(dataEmail, dataEmail)

	dataEmail = printableEmail{
		isSubscribed: false,
		body:         "I want my money back",
	}
	testMultipleInterfaces(dataEmail, dataEmail)

	dataEmail = printableEmail{
		isSubscribed: true,
		body:         "Are you free for a chat?",
	}
	testMultipleInterfaces(dataEmail, dataEmail)

	dataEmail = printableEmail{
		isSubscribed: false,
		body:         "This meeting could have been an email",
	}
	testMultipleInterfaces(dataEmail, dataEmail)
}
