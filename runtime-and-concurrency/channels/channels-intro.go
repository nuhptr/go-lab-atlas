package main

import (
	"fmt"
	"time"
)

/**
 * sendEmailAsync mensimulasikan pengiriman email secara asinkron dengan meluncurkan
 * goroutine terpisah untuk menunggu konfirmasi penerimaan tanpa memblokir pemanggil.
 */
func sendEmailAsync(pesanEmail string) {
	// Goroutine berjalan konkuren sehingga cetak "Email sent" langsung dieksekusi lebih dulu.
	go func() {
		time.Sleep(time.Millisecond * 25)
		fmt.Printf("Email received: '%s'\n", pesanEmail)
	}()

	fmt.Printf("Email sent: '%s'\n", pesanEmail)
}

/**
 * testSendEmailAsync menjalankan sendEmailAsync dan memberi jeda singkat agar
 * goroutine penerima sempat mencetak pesan sebelum pemisah dicetak.
 */
func testSendEmailAsync(pesanEmail string) {
	sendEmailAsync(pesanEmail)
	time.Sleep(time.Millisecond * 60)
	fmt.Println("========================")
}

/**
 * runChannelsIntroExercise menjalankan tiga skenario pengiriman email asinkron
 * untuk mendemonstrasikan perilaku dasar goroutine di Go.
 */
func runChannelsIntroExercise() {
	testSendEmailAsync("Hello there Stacy!")
	testSendEmailAsync("Hi there John!")
	testSendEmailAsync("Hey there Jane!")
}
