package main

import "fmt"

/**
 * runConditionalsExercise mendemonstrasikan penggunaan percabangan if-else
 * untuk memvalidasi panjang pesan terhadap batas maksimum yang diizinkan.
 */
func runConditionalsExercise() {
	panjangPesan := 10
	batasPanjangPesan := 20

	// Output: Trying to send a message of length: 10 and a max length of: 20
	fmt.Println("Trying to send a message of length:", panjangPesan, "and a max length of:", batasPanjangPesan)

	// Memeriksa apakah panjang pesan masih berada dalam batas maksimum.
	if panjangPesan <= batasPanjangPesan {
		fmt.Println("Message sent")
	} else {
		fmt.Println("Message not sent")
	}
}
