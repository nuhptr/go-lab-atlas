package main

import "fmt"

/**
 * runConditionalsExercise mendemonstrasikan penggunaan percabangan if-else
 * untuk memvalidasi panjang pesan terhadap batas maksimum yang diizinkan.
 */
func runConditionalsExercise() {
	messageLength := 10
	maxMessageLength := 20
	fmt.Println("Trying to send a message of length:", messageLength, "and a max length of:", maxMessageLength)

	// Memeriksa apakah panjang pesan masih berada dalam batas maksimum.
	if messageLength <= maxMessageLength {
		fmt.Println("Message sent")
	} else {
		fmt.Println("Message not sent")
	}
}
