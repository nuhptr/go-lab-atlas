package main

import (
	"fmt"
)

/**
 * nestedMessageToSend merepresentasikan pesan yang memiliki struct pengirim
 * dan penerima bersarang di dalamnya.
 * Konsep Go: nested structs (struct di dalam struct) untuk memodelkan data hierarkis.
 */
type nestedMessageToSend struct {
	message   string
	sender    nestedMessageUser
	recipient nestedMessageUser
}

/**
 * nestedMessageUser menyimpan identitas dasar pengguna berupa nama dan nomor telepon.
 * Konsep Go: struct pendukung yang digunakan ulang pada beberapa field struct lain.
 */
type nestedMessageUser struct {
	name   string
	number int
}

/**
 * canSendNestedMessage memvalidasi apakah pesan dapat dikirim dengan memastikan
 * nama dan nomor telepon pengirim maupun penerima tidak bernilai kosong (zero value).
 * Konsep Go: akses field bertingkat (chained dot access) dan guard clause.
 */
func canSendNestedMessage(messagePayload nestedMessageToSend) bool {
	// Memeriksa apakah nomor penerima masih bernilai zero value (0).
	if messagePayload.recipient.number == 0 {
		return false
	}

	// Memeriksa apakah nomor pengirim masih bernilai zero value (0).
	if messagePayload.sender.number == 0 {
		return false
	}

	// Memeriksa apakah nama penerima masih bernilai zero value (string kosong).
	if messagePayload.recipient.name == "" {
		return false
	}

	// Memeriksa apakah nama pengirim masih bernilai zero value (string kosong).
	if messagePayload.sender.name == "" {
		return false
	}

	return true
}

/**
 * testNestedMessage mencetak detail pengiriman pesan beserta status validasinya.
 * Konsep Go: kombinasi pemformatan raw string literal dan percabangan if-else.
 */
func testNestedMessage(messagePayload nestedMessageToSend) {
	fmt.Printf(`sending "%s" from %s (%v) to %s (%v)...`,
		messagePayload.message,
		messagePayload.sender.name,
		messagePayload.sender.number,
		messagePayload.recipient.name,
		messagePayload.recipient.number,
	)
	fmt.Println()

	// Menentukan status pengiriman berdasarkan hasil validasi field bersarang.
	if canSendNestedMessage(messagePayload) {
		fmt.Println("...sent!")
	} else {
		fmt.Println("...can't send message")
	}

	fmt.Println("====================================")
}

/**
 * runNestedStructsExercise menjalankan latihan nested struct dengan berbagai
 * skenario kelengkapan data pengirim dan penerima.
 */
func runNestedStructsExercise() {
	testNestedMessage(nestedMessageToSend{
		message: "you have an appointment tommorow",
		sender: nestedMessageUser{
			name:   "Brenda Halafax",
			number: 16545550987,
		},
		recipient: nestedMessageUser{
			name:   "Sally Sue",
			number: 19035558973,
		},
	})
	testNestedMessage(nestedMessageToSend{
		message: "you have an event tommorow",
		sender: nestedMessageUser{
			number: 16545550987,
		},
		recipient: nestedMessageUser{
			name:   "Suzie Sall",
			number: 0,
		},
	})
	testNestedMessage(nestedMessageToSend{
		message: "you have an party tommorow",
		sender: nestedMessageUser{
			name:   "Njorn Halafax",
			number: 16545550987,
		},
		recipient: nestedMessageUser{
			name:   "Sally Sue",
			number: 19035558973,
		},
	})
	testNestedMessage(nestedMessageToSend{
		message: "you have a birthday tommorow",
		sender: nestedMessageUser{
			name:   "Eli Halafax",
			number: 0,
		},
		recipient: nestedMessageUser{
			name:   "Whitaker Sue",
			number: 19035558973,
		},
	})
}
