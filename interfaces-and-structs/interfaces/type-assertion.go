package main

import (
	"fmt"
)

/**
 * getAssertionExpenseReport mengekstrak alamat tujuan dan biaya dari sebuah
 * nilai interface assertionExpense menggunakan type assertion secara aman.
 * Konsep Go: comma-ok type assertion (nilai, cocok := interfaceValue.(TipeKonkret)).
 */
func getAssertionExpenseReport(expenseItem assertionExpense) (string, float64) {
	// Memeriksa apakah tipe konkret di balik interface adalah assertionEmail.
	emailExpense, isEmail := expenseItem.(assertionEmail)
	if isEmail {
		return emailExpense.toAddress, emailExpense.cost()
	}

	// Memeriksa apakah tipe konkret di balik interface adalah assertionSMS.
	smsExpense, isSMS := expenseItem.(assertionSMS)
	if isSMS {
		return smsExpense.toPhoneNumber, smsExpense.cost()
	}

	return "", 0.0
}

/**
 * cost menghitung biaya pengiriman email berdasarkan status langganan dan panjang isi pesan.
 * Konsep Go: implementasi interface assertionExpense pada struct assertionEmail.
 */
func (emailExpense assertionEmail) cost() float64 {
	if !emailExpense.isSubscribed {
		return float64(len(emailExpense.body)) * .05
	}

	return float64(len(emailExpense.body)) * .01
}

/**
 * cost menghitung biaya pengiriman SMS berdasarkan status langganan dan panjang isi pesan.
 * Konsep Go: implementasi interface assertionExpense pada struct assertionSMS.
 */
func (smsExpense assertionSMS) cost() float64 {
	if !smsExpense.isSubscribed {
		return float64(len(smsExpense.body)) * .1
	}

	return float64(len(smsExpense.body)) * .03
}

/**
 * cost mengembalikan biaya nol untuk tipe pengeluaran yang tidak valid.
 * Konsep Go: implementasi interface assertionExpense pada struct kosong.
 */
func (invalidExpense assertionInvalidExpense) cost() float64 {
	return 0.0
}

/**
 * assertionExpense mendefinisikan kontrak biaya untuk latihan type assertion.
 * Konsep Go: interface dasar yang dapat menyimpan berbagai tipe konkret.
 */
type assertionExpense interface {
	cost() float64
}

/**
 * assertionEmail menyimpan data pengeluaran email beserta alamat tujuan.
 * Konsep Go: struct konkret untuk pengujian type assertion email.
 */
type assertionEmail struct {
	isSubscribed bool
	body         string
	toAddress    string
}

/**
 * assertionSMS menyimpan data pengeluaran SMS beserta nomor telepon tujuan.
 * Konsep Go: struct konkret untuk pengujian type assertion SMS.
 */
type assertionSMS struct {
	isSubscribed  bool
	body          string
	toPhoneNumber string
}

/**
 * assertionInvalidExpense merepresentasikan pengeluaran tidak dikenal untuk
 * menguji jalur fallback saat type assertion gagal.
 * Konsep Go: empty struct (struct{}) yang tidak memakan memori tambahan.
 */
type assertionInvalidExpense struct{}

/**
 * estimateAssertionYearlyCost menghitung estimasi biaya tahunan berdasarkan
 * rata-rata jumlah pesan per tahun.
 * Konsep Go: pemanfaatan interface untuk perhitungan umum tanpa memeriksa tipe konkret.
 */
func estimateAssertionYearlyCost(expenseItem assertionExpense, averageMessagesPerYear int) float64 {
	return expenseItem.cost() * float64(averageMessagesPerYear)
}

/**
 * testTypeAssertion mencetak laporan biaya pengeluaran sesuai tipe konkretnya.
 * Konsep Go: kombinasi pemanggilan fungsi type assertion dan pemeriksaan tipe.
 */
func testTypeAssertion(expenseItem assertionExpense) {
	address, totalCost := getAssertionExpenseReport(expenseItem)

	switch expenseItem.(type) {
	case assertionEmail:
		fmt.Printf("Report: The email going to %s will cost: %.2f\n", address, totalCost)
		fmt.Println("====================================")
	case assertionSMS:
		fmt.Printf("Report: The sms going to %s will cost: %.2f\n", address, totalCost)
		fmt.Println("====================================")
	default:
		fmt.Println("Report: Invalid expense")
		fmt.Println("====================================")
	}
}

/**
 * runTypeAssertionExercise menjalankan latihan type assertion pada interface
 * untuk tipe email, SMS, dan pengeluaran tidak valid.
 */
func runTypeAssertionExercise() {
	testTypeAssertion(assertionEmail{
		isSubscribed: true,
		body:         "hello there",
		toAddress:    "john@does.com",
	})
	testTypeAssertion(assertionEmail{
		isSubscribed: false,
		body:         "This meeting could have been an email",
		toAddress:    "jane@doe.com",
	})
	testTypeAssertion(assertionEmail{
		isSubscribed: false,
		body:         "This meeting could have been an email",
		toAddress:    "elon@doe.com",
	})
	testTypeAssertion(assertionSMS{
		isSubscribed:  false,
		body:          "This meeting could have been an email",
		toPhoneNumber: "+155555509832",
	})
	testTypeAssertion(assertionSMS{
		isSubscribed:  false,
		body:          "This meeting could have been an email",
		toPhoneNumber: "+155555504444",
	})
	testTypeAssertion(assertionInvalidExpense{})
}
