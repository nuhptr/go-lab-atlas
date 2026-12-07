package main

import (
	"fmt"
)

/**
 * getSwitchExpenseReport menentukan alamat tujuan dan biaya pengiriman dari
 * interface switchExpense menggunakan type switch yang lebih ringkas.
 * Konsep Go: type switch (switch nilai := interfaceValue.(type)) untuk menangani banyak tipe konkret.
 */
func getSwitchExpenseReport(dataPengeluaran switchExpense) (string, float64) {
	// Type switch memeriksa tipe konkret di balik interface dan langsung mengikatnya ke pengeluaranBertipe.
	switch pengeluaranBertipe := dataPengeluaran.(type) {
	case switchEmail:
		return pengeluaranBertipe.toAddress, pengeluaranBertipe.cost()
	case switchSMS:
		return pengeluaranBertipe.toPhoneNumber, pengeluaranBertipe.cost()
	default:
		return "", 0.0
	}
}

/**
 * cost menghitung biaya pengiriman email berdasarkan status langganan dan panjang pesan.
 * Konsep Go: implementasi interface switchExpense pada struct switchEmail.
 */
func (pengeluaranEmail switchEmail) cost() float64 {
	if !pengeluaranEmail.isSubscribed {
		return float64(len(pengeluaranEmail.body)) * .05
	}

	return float64(len(pengeluaranEmail.body)) * .01
}

/**
 * cost menghitung biaya pengiriman SMS berdasarkan status langganan dan panjang pesan.
 * Konsep Go: implementasi interface switchExpense pada struct switchSMS.
 */
func (pengeluaranSMS switchSMS) cost() float64 {
	if !pengeluaranSMS.isSubscribed {
		return float64(len(pengeluaranSMS.body)) * .1
	}

	return float64(len(pengeluaranSMS.body)) * .03
}

/**
 * cost mengembalikan biaya nol untuk pengeluaran yang tidak dikenali.
 * Konsep Go: implementasi interface switchExpense pada struct kosong.
 */
func (pengeluaranTidakValid switchInvalidExpense) cost() float64 {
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
func estimateSwitchYearlyCost(dataPengeluaran switchExpense, rataRataPesanPerTahun int) float64 {
	return dataPengeluaran.cost() * float64(rataRataPesanPerTahun)
}

/**
 * testTypeSwitch mencetak laporan biaya pengeluaran menggunakan hasil dari
 * getSwitchExpenseReport dan type switch.
 * Konsep Go: type switch tanpa variabel pengikat saat hanya jenis tipenya yang dibutuhkan.
 */
func testTypeSwitch(dataPengeluaran switchExpense) {
	alamatTujuan, totalBiaya := getSwitchExpenseReport(dataPengeluaran)

	switch dataPengeluaran.(type) {
	case switchEmail:
		fmt.Printf("Report: The email going to %s will cost: %.2f\n", alamatTujuan, totalBiaya)
		fmt.Println("====================================")
	case switchSMS:
		fmt.Printf("Report: The sms going to %s will cost: %.2f\n", alamatTujuan, totalBiaya)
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
