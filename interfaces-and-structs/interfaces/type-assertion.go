package main

import (
	"fmt"
)

/**
 * getAssertionExpenseReport mengekstrak alamat tujuan dan biaya dari sebuah
 * nilai interface assertionExpense menggunakan type assertion secara aman.
 * Konsep Go: comma-ok type assertion (nilai, cocok := interfaceValue.(TipeKonkret)).
 */
func getAssertionExpenseReport(dataPengeluaran assertionExpense) (string, float64) {
	// Memeriksa apakah tipe konkret di balik interface adalah assertionEmail.
	pengeluaranEmail, apakahEmail := dataPengeluaran.(assertionEmail)
	if apakahEmail {
		return pengeluaranEmail.toAddress, pengeluaranEmail.cost()
	}

	// Memeriksa apakah tipe konkret di balik interface adalah assertionSMS.
	pengeluaranSMS, apakahSMS := dataPengeluaran.(assertionSMS)
	if apakahSMS {
		return pengeluaranSMS.toPhoneNumber, pengeluaranSMS.cost()
	}

	return "", 0.0
}

/**
 * cost menghitung biaya pengiriman email berdasarkan status langganan dan panjang isi pesan.
 * Konsep Go: implementasi interface assertionExpense pada struct assertionEmail.
 */
func (pengeluaranEmail assertionEmail) cost() float64 {
	if !pengeluaranEmail.isSubscribed {
		return float64(len(pengeluaranEmail.body)) * .05
	}

	return float64(len(pengeluaranEmail.body)) * .01
}

/**
 * cost menghitung biaya pengiriman SMS berdasarkan status langganan dan panjang isi pesan.
 * Konsep Go: implementasi interface assertionExpense pada struct assertionSMS.
 */
func (pengeluaranSMS assertionSMS) cost() float64 {
	if !pengeluaranSMS.isSubscribed {
		return float64(len(pengeluaranSMS.body)) * .1
	}

	return float64(len(pengeluaranSMS.body)) * .03
}

/**
 * cost mengembalikan biaya nol untuk tipe pengeluaran yang tidak valid.
 * Konsep Go: implementasi interface assertionExpense pada struct kosong.
 */
func (pengeluaranTidakValid assertionInvalidExpense) cost() float64 {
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
func estimateAssertionYearlyCost(dataPengeluaran assertionExpense, rataRataPesanPerTahun int) float64 {
	return dataPengeluaran.cost() * float64(rataRataPesanPerTahun)
}

/**
 * testTypeAssertion mencetak laporan biaya pengeluaran sesuai tipe konkretnya.
 * Konsep Go: kombinasi pemanggilan fungsi type assertion dan pemeriksaan tipe.
 */
func testTypeAssertion(dataPengeluaran assertionExpense) {
	alamatTujuan, totalBiaya := getAssertionExpenseReport(dataPengeluaran)

	switch dataPengeluaran.(type) {
	case assertionEmail:
		fmt.Printf("Report: The email going to %s will cost: %.2f\n", alamatTujuan, totalBiaya)
		fmt.Println("====================================")
	case assertionSMS:
		fmt.Printf("Report: The sms going to %s will cost: %.2f\n", alamatTujuan, totalBiaya)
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
