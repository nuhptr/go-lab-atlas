package main

import (
	"errors"
	"fmt"
)

const (
	planFree = "free"
	planPro  = "pro"
)

/**
 * getMessageWithRetriesForPlan mengembalikan slice pesan percobaan ulang
 * berdasarkan paket langganan pengguna, atau error jika paket tidak didukung.
 * Konsep Go: membuat slice dari array menggunakan ekspresi slicing ([:], [0:2]).
 */
func getMessageWithRetriesForPlan(plan string) ([]string, error) {
	allMessages := getSliceMessageWithRetries()

	// Paket pro mendapatkan seluruh elemen array sebagai slice.
	if plan == planPro {
		return allMessages[:], nil
	}

	// Paket gratis hanya mendapatkan dua pesan pertama (indeks 0 dan 1).
	if plan == planFree {
		return allMessages[0:2], nil
	}

	// Mengembalikan slice nil dan error jika paket tidak dikenali.
	return nil, errors.New("unsupported plan")
}

/**
 * getSliceMessageWithRetries menyediakan array dasar berisi tiga pesan
 * percobaan ulang yang kemudian di-slice sesuai paket langganan.
 * Konsep Go: backing array sebagai sumber data untuk slice.
 */
func getSliceMessageWithRetries() [3]string {
	return [3]string{
		"click here to sign up",
		"pretty please click here",
		"we beg you to sign up",
	}
}

/**
 * testMessageRetriesForPlan menguji pengambilan slice pesan untuk paket tertentu
 * serta menampilkan proses pengiriman atau pesan error yang terjadi.
 * Konsep Go: defer untuk pemisah output, penanganan error, dan iterasi slice.
 */
func testMessageRetriesForPlan(recipientName string, doneAtIndex int, plan string) {
	// Menjamin garis pemisah selalu dicetak saat fungsi selesai dieksekusi.
	defer fmt.Println("=====================================")
	fmt.Printf("sending to %v...", recipientName)
	fmt.Println()

	messages, planError := getMessageWithRetriesForPlan(plan)
	if planError != nil {
		fmt.Println("Error:", planError)

		return
	}

	for index := 0; index < len(messages); index++ {
		messageText := messages[index]
		fmt.Printf(`sending: "%v"`, messageText)
		fmt.Println()

		// Hentikan pengiriman ketika penerima merespons pada indeks yang ditentukan.
		if index == doneAtIndex {
			fmt.Println("they responded!")
			break
		}

		// Cetak status tanpa respons jika semua pesan pada slice sudah terkirim.
		if index == len(messages)-1 {
			fmt.Println("no response")
		}
	}
}

/**
 * runSlicesExercise menjalankan seluruh kasus uji pembuatan slice dari array
 * untuk paket gratis, pro, dan paket tidak valid.
 */
func runSlicesExercise() {
	testMessageRetriesForPlan("Ozgur", 3, planFree)
	testMessageRetriesForPlan("Jeff", 3, planPro)
	testMessageRetriesForPlan("Sally", 2, planPro)
	testMessageRetriesForPlan("Sally", 3, "no plan")
}
