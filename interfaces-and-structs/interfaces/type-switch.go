package main

import (
	"fmt"
)

/**
 * getSwitchExpenseReport menentukan alamat tujuan dan biaya pengiriman dari
 * interface switchExpense menggunakan type switch yang lebih ringkas.
 * Konsep Go: type switch (switch nilai := interfaceValue.(type)) untuk menangani banyak tipe konkret.
 */
func getSwitchExpenseReport(expenseItem switchExpense) (string, float64) {
	// Type switch memeriksa tipe konkret di balik interface dan langsung mengikatnya ke typedExpense.
	switch typedExpense := expenseItem.(type) {
	case switchEmail:
		return typedExpense.toAddress, typedExpense.cost()
	case switchSMS:
		return typedExpense.toPhoneNumber, typedExpense.cost()
	default:
		return "", 0.0
	}
}

/**
 * cost menghitung biaya pengiriman email berdasarkan status langganan dan panjang pesan.
 * Konsep Go: implementasi interface switchExpense pada struct switchEmail.
 */
func (emailExpense switchEmail) cost() float64 {
	if !emailExpense.isSubscribed {
		return float64(len(emailExpense.body)) * .05
	}

	return float64(len(emailExpense.body)) * .01
}

/**
 * cost menghitung biaya pengiriman SMS berdasarkan status langganan dan panjang pesan.
 * Konsep Go: implementasi interface switchExpense pada struct switchSMS.
 */
func (smsExpense switchSMS) cost() float64 {
	if !smsExpense.isSubscribed {
		return float64(len(smsExpense.body)) * .1
	}

	return float64(len(smsExpense.body)) * .03
}

/**
 * cost mengembalikan biaya nol untuk pengeluaran yang tidak dikenali.
 * Konsep Go: implementasi interface switchExpense pada struct kosong.
 */
func (invalidExpense switchInvalidExpense) cost() float64 {
	return 0.0
}

/**
 * switchExpense mendefinisikan kontrak biaya untuk latihan type switch.
 * Konsep Go: interface yang menyimpan berbagai tipe pengeluaran pesan.
 */
type switchExpense interface {
	cost() float64
}

/**
 * switchEmail menyimpan data pengeluaran email beserta alamat tujuan.
 * Konsep Go: struct konkret untuk cabang case switchEmail pada type switch.
 */
type switchEmail struct {
	isSubscribed bool
	body         string
	toAddress    string
}

/**
 * switchSMS menyimpan data pengeluaran SMS beserta nomor telepon tujuan.
 * Konsep Go: struct konkret untuk cabang case switchSMS pada type switch.
 */
type switchSMS struct {
	isSubscribed  bool
	body          string
	toPhoneNumber string
}

/**
 * switchInvalidExpense merepresentasikan pengeluaran tidak valid untuk menguji
 * cabang default pada type switch.
 * Konsep Go: empty struct (struct{}) sebagai tipe fallback.
 */
type switchInvalidExpense struct{}

/**
 * estimateSwitchYearlyCost menghitung perkiraan biaya tahunan dari sebuah
 * pengeluaran berdasarkan rata-rata jumlah pesan per tahun.
 * Konsep Go: operasi berbasis interface tanpa perlu mengetahui tipe konkretnya.
 */
func estimateSwitchYearlyCost(expenseItem switchExpense, averageMessagesPerYear int) float64 {
	return expenseItem.cost() * float64(averageMessagesPerYear)
}

/**
 * testTypeSwitch mencetak laporan biaya pengeluaran menggunakan hasil dari
 * getSwitchExpenseReport dan type switch.
 * Konsep Go: type switch tanpa variabel pengikat saat hanya jenis tipenya yang dibutuhkan.
 */
func testTypeSwitch(expenseItem switchExpense) {
	address, totalCost := getSwitchExpenseReport(expenseItem)

	switch expenseItem.(type) {
	case switchEmail:
		fmt.Printf("Report: The email going to %s will cost: %.2f\n", address, totalCost)
		fmt.Println("====================================")
	case switchSMS:
		fmt.Printf("Report: The sms going to %s will cost: %.2f\n", address, totalCost)
		fmt.Println("====================================")
	default:
		fmt.Println("Report: Invalid expense")
		fmt.Println("====================================")
	}
}

/**
 * runTypeSwitchExercise menjalankan latihan type switch untuk membedakan
 * tipe email, SMS, dan pengeluaran tidak valid di balik interface.
 */
func runTypeSwitchExercise() {
	testTypeSwitch(switchEmail{
		isSubscribed: true,
		body:         "hello there",
		toAddress:    "john@does.com",
	})
	testTypeSwitch(switchEmail{
		isSubscribed: false,
		body:         "This meeting could have been an email",
		toAddress:    "jane@doe.com",
	})
	testTypeSwitch(switchEmail{
		isSubscribed: false,
		body:         "Wanna catch up later?",
		toAddress:    "elon@doe.com",
	})
	testTypeSwitch(switchSMS{
		isSubscribed:  false,
		body:          "I'm a Nigerian prince, please send me your bank info so I can deposit $1000 dollars",
		toPhoneNumber: "+155555509832",
	})
	testTypeSwitch(switchSMS{
		isSubscribed:  false,
		body:          "I don't need this",
		toPhoneNumber: "+155555504444",
	})
	testTypeSwitch(switchInvalidExpense{})
}
