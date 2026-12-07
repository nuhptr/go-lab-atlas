package main

import (
	"fmt"
)

/**
 * cost menghitung biaya pengiriman email berdasarkan panjang isi pesan dan
 * status langganan pengirim.
 * Konsep Go: method untuk memenuhi interface printableExpense.
 */
func (emailItem printableEmail) cost() float64 {
	// Pengguna yang belum berlangganan dikenakan tarif lebih tinggi per karakter.
	if !emailItem.isSubscribed {
		return float64(len(emailItem.body)) * .05
	}

	return float64(len(emailItem.body)) * .01
}

/**
 * print menampilkan isi pesan email ke layar.
 * Konsep Go: method untuk memenuhi interface messagePrinter pada struct yang sama.
 */
func (emailItem printableEmail) print() {
	fmt.Println(emailItem.body)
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
func printMessage(printer messagePrinter) {
	printer.print()
}

/**
 * testMultipleInterfaces menampilkan biaya pengiriman dan isi pesan menggunakan
 * dua parameter interface terpisah yang dapat diisi oleh satu instance yang sama.
 * Konsep Go: multiple interfaces pada satu tipe konkret.
 */
func testMultipleInterfaces(expenseItem printableExpense, printer messagePrinter) {
	fmt.Printf("Printing with cost: $%.2f ...\n", expenseItem.cost())
	printMessage(printer)
	fmt.Println("====================================")
}

/**
 * runMultipleInterfacesExercise menjalankan latihan implementasi banyak interface
 * sekaligus pada struct printableEmail.
 */
func runMultipleInterfacesExercise() {
	// Satu nilai printableEmail memenuhi printableExpense sekaligus messagePrinter.
	emailItem := printableEmail{
		isSubscribed: true,
		body:         "hello there",
	}
	testMultipleInterfaces(emailItem, emailItem)

	emailItem = printableEmail{
		isSubscribed: false,
		body:         "I want my money back",
	}
	testMultipleInterfaces(emailItem, emailItem)

	emailItem = printableEmail{
		isSubscribed: true,
		body:         "Are you free for a chat?",
	}
	testMultipleInterfaces(emailItem, emailItem)

	emailItem = printableEmail{
		isSubscribed: false,
		body:         "This meeting could have been an email",
	}
	testMultipleInterfaces(emailItem, emailItem)
}
