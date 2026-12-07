package main

import (
	"fmt"
	"strings"
)

/**
 * removeProfanitySafely menyensor kata-kata kurang pantas melalui pointer string
 * dengan pemeriksaan nil terlebih dahulu agar tidak menyebabkan runtime panic.
 * Konsep Go: nil pointer guard sebelum melakukan dereference (*message).
 */
func removeProfanitySafely(message *string) {
	// Menghindari nil pointer dereference panic jika pemanggil mengirim nil.
	if message == nil {
		return
	}

	messageValue := *message
	messageValue = strings.ReplaceAll(messageValue, "dang", "****")
	messageValue = strings.ReplaceAll(messageValue, "shoot", "*****")
	messageValue = strings.ReplaceAll(messageValue, "heck", "****")
	*message = messageValue
}

/**
 * testRemoveProfanitySafely menguji penyensoran pesan termasuk kasus string kosong
 * yang disimulasikan sebagai pointer nil.
 */
func testRemoveProfanitySafely(messages []string) {
	for _, message := range messages {
		if message == "" {
			// Mengirim nil secara eksplisit untuk memverifikasi keamanan fungsi.
			removeProfanitySafely(nil)
			fmt.Println("nil message detected")
		} else {
			removeProfanitySafely(&message)
			fmt.Println(message)
		}
	}
}

/**
 * runNilDereferenceExercise menjalankan skenario pengujian pointer valid dan nil
 * untuk mendemonstrasikan penanganan nil dereference yang aman.
 */
func runNilDereferenceExercise() {
	firstMessages := []string{
		"well shoot, this is awful",
		"",
		"dang robots",
		"dang them to heck",
		"",
	}

	secondMessages := []string{
		"well shoot",
		"",
		"Allan is going straight to heck",
		"dang... that's a tough break",
		"",
	}

	testRemoveProfanitySafely(firstMessages)
	testRemoveProfanitySafely(secondMessages)
}
