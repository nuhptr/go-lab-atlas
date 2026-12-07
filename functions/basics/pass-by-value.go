package main

import "fmt"

/**
 * incrementSends mengembalikan jumlah pesan terkirim yang baru setelah ditambah
 * tambahanPesan, mendemonstrasikan mekanisme pass-by-value di Go.
 */
func incrementSends(jumlahPesanTerkirim, tambahanPesan int) int {
	// Karena Go mengirim argumen secara salinan (pass-by-value), hasil perubahan harus dikembalikan.
	return jumlahPesanTerkirim + tambahanPesan
}

/**
 * runPassByValueExercise mendemonstrasikan bahwa nilai variabel asal hanya berubah
 * apabila hasil kembalian fungsi ditugaskan kembali ke variabel tersebut.
 */
func runPassByValueExercise() {
	jumlahPesanTerkirim := 430
	const tambahanPesan = 25

	// Nilai kembalian dari incrementSends disimpan kembali ke jumlahPesanTerkirim.
	jumlahPesanTerkirim = incrementSends(jumlahPesanTerkirim, tambahanPesan)
	fmt.Println("you've sent", jumlahPesanTerkirim, "messages")
}
