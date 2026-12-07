package main

import "fmt"

/**
 * incrementSends mengembalikan jumlah pesan terkirim yang baru setelah ditambah
 * sendsToAdd, mendemonstrasikan mekanisme pass-by-value di Go.
 */
func incrementSends(sendsSoFar, sendsToAdd int) int {
	// Karena Go mengirim argumen secara salinan (pass-by-value), hasil perubahan harus dikembalikan.
	return sendsSoFar + sendsToAdd
}

/**
 * runPassByValueExercise mendemonstrasikan bahwa nilai variabel asal hanya berubah
 * apabila hasil kembalian fungsi ditugaskan kembali ke variabel tersebut.
 */
func runPassByValueExercise() {
	sendsSoFar := 430
	const sendsToAdd = 25

	// Nilai kembalian dari incrementSends disimpan kembali ke sendsSoFar.
	sendsSoFar = incrementSends(sendsSoFar, sendsToAdd)
	fmt.Println("you've sent", sendsSoFar, "messages")
}
