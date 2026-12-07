package main

import (
	"fmt"
)

/**
 * sendSMSToCouple mengirimkan SMS kepada pelanggan dan pasangannya, lalu
 * menjumlahkan total biayanya jika kedua pengiriman berhasil tanpa error.
 * Konsep Go: idiomatic error handling dengan pengecekan nilai error segera setelah pemanggilan fungsi.
 */
func sendSMSToCouple(messageToCustomer, messageToSpouse string) (float64, error) {
	// Mengirim pesan ke pelanggan dan langsung memeriksa error sebelum melanjutkan.
	customerCost, customerSendError := sendSingleSMS(messageToCustomer)
	if customerSendError != nil {
		return 0.0, customerSendError
	}

	// Mengirim pesan ke pasangan dan meneruskan error jika pengiriman gagal.
	spouseCost, spouseSendError := sendSingleSMS(messageToSpouse)
	if spouseSendError != nil {
		return 0, spouseSendError
	}

	return spouseCost + customerCost, nil
}

/**
 * sendSingleSMS memvalidasi panjang pesan SMS terhadap batas maksimum karakter
 * dan mengembalikan biaya pengiriman atau error jika melebihi batas.
 * Konsep Go: fungsi dengan multiple return values (hasil, error) dan fmt.Errorf.
 */
func sendSingleSMS(message string) (float64, error) {
	const maximumTextLength = 25
	const costPerCharacter = .0002

	// Mengembalikan error terformat apabila panjang teks melampaui batas maksimum.
	if len(message) > maximumTextLength {
		return 0.0, fmt.Errorf("can't send texts over %v characters", maximumTextLength)
	}

	return costPerCharacter * float64(len(message)), nil
}

/**
 * testSendSMSToCouple menguji pengiriman SMS berpasangan dan menampilkan total
 * biaya atau pesan error yang terjadi.
 * Konsep Go: penggunaan defer untuk selalu mencetak pemisah di akhir eksekusi fungsi.
 */
func testSendSMSToCouple(messageToCustomer, messageToSpouse string) {
	// defer memastikan garis pemisah tetap dicetak baik saat berhasil maupun saat return lebih awal karena error.
	defer fmt.Println("========")

	fmt.Println("Message for customer:", messageToCustomer)
	fmt.Println("Message for spouse:", messageToSpouse)

	totalCost, sendError := sendSMSToCouple(messageToCustomer, messageToSpouse)
	if sendError != nil {
		fmt.Println("Error:", sendError)

		return
	}

	fmt.Printf("Total cost: $%.4f\n", totalCost)
}

/**
 * runErrorsIntroExercise menjalankan latihan dasar penanganan error di Go
 * dengan kombinasi pesan yang valid dan terlalu panjang.
 */
func runErrorsIntroExercise() {
	testSendSMSToCouple(
		"Thanks for coming in to our flower shop today!",
		"We hope you enjoyed your gift.",
	)
	testSendSMSToCouple(
		"Thanks for joining us!",
		"Have a good day.",
	)
	testSendSMSToCouple(
		"Thank you.",
		"Enjoy!",
	)
	testSendSMSToCouple(
		"We loved having you in!",
		"We hope the rest of your evening is absolutely fantastic.",
	)
}
