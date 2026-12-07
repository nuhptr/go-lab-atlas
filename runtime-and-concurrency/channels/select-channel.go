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
func logMessages(emailChannel, smsChannel chan string) {
	for {
		// Statement select menunggu secara bersamaan sampai salah satu channel siap dibaca.
		select {
		case emailMessage, isOpen := <-emailChannel:
			if !isOpen {
				return
			}

			logEmailMessage(emailMessage)
		case smsMessage, isOpen := <-smsChannel:
			if !isOpen {
				return
			}

			logSmsMessage(smsMessage)
		}
	}
}

/**
 * logSmsMessage mencetak pesan SMS yang diterima ke terminal.
 */
func logSmsMessage(smsMessage string) {
	fmt.Println("SMS:", smsMessage)
}

/**
 * logEmailMessage mencetak pesan email yang diterima ke terminal.
 */
func logEmailMessage(emailMessage string) {
	fmt.Println("Email:", emailMessage)
}

/**
 * sendToLogger mensimulasikan pengiriman SMS dan email secara asinkron dengan jeda acak
 * menggunakan generator angka acak deterministik, lalu menutup kedua channel setelah selesai.
 */
func sendToLogger(smsMessages, emailMessages []string, randomGenerator *rand.Rand) (chan string, chan string) {
	smsChannel := make(chan string)
	emailChannel := make(chan string)

	go func() {
		for index := 0; index < len(smsMessages) && index < len(emailMessages); index++ {
			doneChannel := make(chan struct{})
			smsText := smsMessages[index]
			emailText := emailMessages[index]
			smsDelay := time.Millisecond * time.Duration(randomGenerator.Intn(50))
			emailDelay := time.Millisecond * time.Duration(randomGenerator.Intn(50))

			go func() {
				time.Sleep(smsDelay)
				smsChannel <- smsText
				doneChannel <- struct{}{}
			}()

			go func() {
				time.Sleep(emailDelay)
				emailChannel <- emailText
				doneChannel <- struct{}{}
			}()

			// Menunggu kedua pengiriman pada iterasi saat ini selesai sebelum lanjut ke pasangan berikutnya.
			<-doneChannel
			<-doneChannel
			time.Sleep(5 * time.Millisecond)
		}

		close(smsChannel)
		close(emailChannel)
	}()

	return smsChannel, emailChannel
}

/**
 * testLogMessages menghubungkan produser pesan SMS/email dengan logMessages
 * untuk mendemonstrasikan multiplexing channel memakai select.
 */
func testLogMessages(smsMessages []string, emailMessages []string, randomGenerator *rand.Rand) {
	fmt.Println("Starting...")

	smsChannel, emailChannel := sendToLogger(smsMessages, emailMessages, randomGenerator)
	logMessages(emailChannel, smsChannel)
	fmt.Println("===============================")
}

/**
 * runSelectChannelExercise menjalankan dua skenario logging pesan konkuren
 * dengan urutan kedatangan acak yang deterministik.
 */
func runSelectChannelExercise() {
	// Menggunakan rand.New dengan seed tetap agar urutan pengujian deterministik tanpa fungsi deprecated.
	randomGenerator := rand.New(rand.NewSource(0))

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
		randomGenerator,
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
		randomGenerator,
	)
}
