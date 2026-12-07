package main

import (
	"fmt"
)

/**
 * sendSMSToCouple mengirimkan SMS kepada pelanggan dan pasangannya, lalu
 * menjumlahkan total biayanya jika kedua pengiriman berhasil tanpa error.
 * Konsep Go: idiomatic error handling dengan pengecekan nilai error segera setelah pemanggilan fungsi.
 */
func sendSMSToCouple(pesanUntukPelanggan, pesanUntukPasangan string) (float64, error) {
	// Mengirim pesan ke pelanggan dan langsung memeriksa error sebelum melanjutkan.
	biayaPelanggan, galatPengirimanPelanggan := sendSingleSMS(pesanUntukPelanggan)
	if galatPengirimanPelanggan != nil {
		return 0.0, galatPengirimanPelanggan
	}

	// Mengirim pesan ke pasangan dan meneruskan error jika pengiriman gagal.
	biayaPasangan, galatPengirimanPasangan := sendSingleSMS(pesanUntukPasangan)
	if galatPengirimanPasangan != nil {
		return 0, galatPengirimanPasangan
	}

	return biayaPasangan + biayaPelanggan, nil
}

/**
 * sendSingleSMS memvalidasi panjang pesan SMS terhadap batas maksimum karakter
 * dan mengembalikan biaya pengiriman atau error jika melebihi batas.
 * Konsep Go: fungsi dengan multiple return values (hasil, error) dan fmt.Errorf.
 */
func sendSingleSMS(isiPesan string) (float64, error) {
	const panjangTeksMaksimum = 25
	const biayaPerKarakter = .0002

	// Mengembalikan error terformat apabila panjang teks melampaui batas maksimum.
	if len(isiPesan) > panjangTeksMaksimum {
		return 0.0, fmt.Errorf("can't send texts over %v characters", panjangTeksMaksimum)
	}

	return biayaPerKarakter * float64(len(isiPesan)), nil
}

/**
 * testSendSMSToCouple menguji pengiriman SMS berpasangan dan menampilkan total
 * biaya atau pesan error yang terjadi.
 * Konsep Go: penggunaan defer untuk selalu mencetak pemisah di akhir eksekusi fungsi.
 */
func testSendSMSToCouple(pesanUntukPelanggan, pesanUntukPasangan string) {
	// defer memastikan garis pemisah tetap dicetak baik saat berhasil maupun saat return lebih awal karena error.
	defer fmt.Println("========")

	fmt.Println("Message for customer:", pesanUntukPelanggan)
	fmt.Println("Message for spouse:", pesanUntukPasangan)

	totalBiaya, galatPengiriman := sendSMSToCouple(pesanUntukPelanggan, pesanUntukPasangan)
	if galatPengiriman != nil {
		fmt.Println("Error:", galatPengiriman)

		return
	}

	fmt.Printf("Total cost: $%.4f\n", totalBiaya)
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
