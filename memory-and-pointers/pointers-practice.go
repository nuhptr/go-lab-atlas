package main

import (
	"fmt"
	"strings"
)

/**
 * removeProfanity menyensor kata-kata kurang pantas secara langsung pada nilai
 * string yang ditunjuk oleh pointer message.
 * Konsep Go: dereference pointer (*message) untuk membaca dan memodifikasi nilai asli di memori.
 */
func removeProfanity(message *string) {
	// Membaca nilai string asli dari alamat memori yang ditunjuk pointer.
	messageValue := *message
	messageValue = strings.ReplaceAll(messageValue, "dang", "****")
	messageValue = strings.ReplaceAll(messageValue, "shoot", "*****")
	messageValue = strings.ReplaceAll(messageValue, "heck", "****")
	// Menulis kembali hasil sensor ke alamat memori asli melalui pointer.
	*message = messageValue
}

/**
 * testRemoveProfanity meneruskan alamat memori (&message) dari setiap pesan
 * ke removeProfanity dan mencetak hasil modifikasi in-place.
 * Konsep Go: operator address-of (&) untuk membuat pointer ke sebuah variabel.
 */
func testRemoveProfanity(messages []string) {
	for _, message := range messages {
		// Mengirim pointer ke variabel message agar fungsi dapat mengubah isinya langsung.
		removeProfanity(&message)
		fmt.Println(message)
	}
}

/**
 * runPointersPracticeExercise menjalankan beberapa daftar pesan untuk
 * mendemonstrasikan mutasi string melalui pointer.
 */
func runPointersPracticeExercise() {
	firstMessages := []string{
		"well shoot, this is awful",
		"dang robots",
		"dang them to heck",
	}

	secondMessages := []string{
		"well shoot",
		"Allan is going straight to heck",
		"dang... that's a tough break",
	}

	testRemoveProfanity(firstMessages)
	testRemoveProfanity(secondMessages)
}
