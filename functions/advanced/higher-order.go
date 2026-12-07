package main

import "fmt"

/**
 * getFormattedMessages menerapkan fungsi pemformat ke setiap pesan di dalam slice
 * sebagai contoh higher-order function yang menerima fungsi lain sebagai parameter.
 */
func getFormattedMessages(daftarPesan []string, pemformat func(string) string) []string {
	daftarPesanTerformat := []string{}

	// Memanggil fungsi pemformat untuk setiap elemen pesan dan menyimpan hasilnya ke slice baru.
	for _, pesan := range daftarPesan {
		daftarPesanTerformat = append(daftarPesanTerformat, pemformat(pesan))
	}

	return daftarPesanTerformat
}

/**
 * addSignature menambahkan tanda tangan penutup di akhir pesan.
 */
func addSignature(pesan string) string {
	return pesan + " Kind regards."
}

/**
 * addGreeting menambahkan salam pembuka di awal pesan.
 */
func addGreeting(pesan string) string {
	return "Hello! " + pesan
}

/**
 * testHigherOrder menjalankan pengujian getFormattedMessages dengan pemformat tertentu
 * dan mencetak perbandingan pesan asli dengan hasil formatnya.
 */
func testHigherOrder(daftarPesan []string, pemformat func(string) string) {
	// defer memastikan garis pemisah selalu dicetak saat fungsi testHigherOrder selesai.
	defer fmt.Println("====================================")

	daftarPesanTerformat := getFormattedMessages(daftarPesan, pemformat)

	if len(daftarPesanTerformat) != len(daftarPesan) {
		fmt.Println("The number of messages returned is incorrect.")

		return
	}

	for indeks, pesan := range daftarPesan {
		pesanTerformat := daftarPesanTerformat[indeks]
		fmt.Printf(" * %s -> %s\n", pesan, pesanTerformat)
	}
}

/**
 * runHigherOrderExercise menjalankan latihan higher-order function dengan dua
 * fungsi formatter berbeda: addSignature dan addGreeting.
 */
func runHigherOrderExercise() {
	testHigherOrder([]string{
		"Thanks for getting back to me.",
		"Great to see you again.",
		"I would love to hang out this weekend.",
		"Got any hot stock tips?",
	}, addSignature)
	testHigherOrder([]string{
		"Thanks for getting back to me.",
		"Great to see you again.",
		"I would love to hang out this weekend.",
		"Got any hot stock tips?",
	}, addGreeting)
}
