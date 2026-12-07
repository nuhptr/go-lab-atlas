package main

import (
	"fmt"
	"math/rand"
	"time"
)

/**
 * logMessages memantau dua channel (email dan SMS) secara bersamaan menggunakan statement select
 * dan mencatat setiap pesan yang tiba lebih dulu hingga salah satu channel ditutup.
 */
func logMessages(saluranEmail, saluranSms chan string) {
	for {
		// Statement select menunggu secara bersamaan sampai salah satu channel siap dibaca.
		select {
		case pesanEmail, masihTerbuka := <-saluranEmail:
			if !masihTerbuka {
				return
			}

			logEmailMessage(pesanEmail)
		case pesanSms, masihTerbuka := <-saluranSms:
			if !masihTerbuka {
				return
			}

			logSmsMessage(pesanSms)
		}
	}
}

/**
 * logSmsMessage mencetak pesan SMS yang diterima ke terminal.
 */
func logSmsMessage(pesanSms string) {
	fmt.Println("SMS:", pesanSms)
}

/**
 * logEmailMessage mencetak pesan email yang diterima ke terminal.
 */
func logEmailMessage(pesanEmail string) {
	fmt.Println("Email:", pesanEmail)
}

/**
 * sendToLogger mensimulasikan pengiriman SMS dan email secara asinkron dengan jeda acak
 * menggunakan generator angka acak deterministik, lalu menutup kedua channel setelah selesai.
 */
func sendToLogger(daftarPesanSms, daftarPesanEmail []string, penghasilAcak *rand.Rand) (chan string, chan string) {
	saluranSms := make(chan string)
	saluranEmail := make(chan string)

	go func() {
		for indeks := 0; indeks < len(daftarPesanSms) && indeks < len(daftarPesanEmail); indeks++ {
			saluranSelesai := make(chan struct{})
			teksSms := daftarPesanSms[indeks]
			teksEmail := daftarPesanEmail[indeks]
			jedaSms := time.Millisecond * time.Duration(penghasilAcak.Intn(50))
			jedaEmail := time.Millisecond * time.Duration(penghasilAcak.Intn(50))

			go func() {
				time.Sleep(jedaSms)
				saluranSms <- teksSms
				saluranSelesai <- struct{}{}
			}()

			go func() {
				time.Sleep(jedaEmail)
				saluranEmail <- teksEmail
				saluranSelesai <- struct{}{}
			}()

			// Menunggu kedua pengiriman pada iterasi saat ini selesai sebelum lanjut ke pasangan berikutnya.
			<-saluranSelesai
			<-saluranSelesai
			time.Sleep(5 * time.Millisecond)
		}

		close(saluranSms)
		close(saluranEmail)
	}()

	return saluranSms, saluranEmail
}

/**
 * testLogMessages menghubungkan produser pesan SMS/email dengan logMessages
 * untuk mendemonstrasikan multiplexing channel memakai select.
 */
func testLogMessages(daftarPesanSms []string, daftarPesanEmail []string, penghasilAcak *rand.Rand) {
	fmt.Println("Starting...")

	saluranSms, saluranEmail := sendToLogger(daftarPesanSms, daftarPesanEmail, penghasilAcak)
	logMessages(saluranEmail, saluranSms)
	fmt.Println("===============================")
}

/**
 * runSelectChannelExercise menjalankan dua skenario logging pesan konkuren
 * dengan urutan kedatangan acak yang deterministik.
 */
func runSelectChannelExercise() {
	// Menggunakan rand.New dengan seed tetap agar urutan pengujian deterministik tanpa fungsi deprecated.
	penghasilAcak := rand.New(rand.NewSource(0))

	testLogMessages(
		[]string{
			"hi friend",
			"What's going on?",
			"Welcome to the business",
			"I'll pay you to be my friend",
		},
		[]string{
			"Will you make your appointment?",
			"Let's be friends",
			"What are you doing?",
			"I can't believe you've done this.",
		},
		penghasilAcak,
	)

	testLogMessages(
		[]string{
			"this song slaps hard",
			"yooo hoooo",
			"i'm a big fan",
		},
		[]string{
			"What do you think of this song?",
			"I hate this band",
			"Can you believe this song?",
		},
		penghasilAcak,
	)
}
