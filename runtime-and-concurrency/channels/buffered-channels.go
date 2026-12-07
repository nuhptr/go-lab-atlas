package main

import "fmt"

/**
 * addEmailsToQueue memasukkan seluruh daftar email ke dalam buffered channel
 * berkapasitas sesuai panjang slice sehingga pengiriman tidak memblokir meski belum ada pembaca.
 */
func addEmailsToQueue(emails []string) chan string {
	// Membuat buffered channel dengan kapasitas len(emails) agar semua email langsung muat di buffer.
	emailsToSendChannel := make(chan string, len(emails))

	for _, emailContent := range emails {
		emailsToSendChannel <- emailContent
	}

	return emailsToSendChannel
}

/**
 * sendQueuedEmails membaca sejumlah batchSize pesan email dari channel antrean
 * dan menampilkannya sebagai simulasi pengiriman.
 */
func sendQueuedEmails(batchSize int, emailChannel chan string) {
	for index := 0; index < batchSize; index++ {
		emailContent := <-emailChannel
		fmt.Println("Sending email:", emailContent)
	}
}

/**
 * testBufferedEmailQueue menguji proses memasukkan email ke buffered channel
 * lalu mengirim seluruh antrean secara berurutan.
 */
func testBufferedEmailQueue(emails ...string) {
	fmt.Printf("Adding %v emails to queue...\n", len(emails))
	emailChannel := addEmailsToQueue(emails)
	fmt.Println("Sending emails...")
	sendQueuedEmails(len(emails), emailChannel)
	fmt.Println("==========================================")
}

/**
 * runBufferedChannelsExercise menjalankan tiga batch pengujian buffered channel
 * dengan jumlah email yang berbeda.
 */
func runBufferedChannelsExercise() {
	testBufferedEmailQueue("Hello John, tell Kathy I said hi", "Whazzup bruther")
	testBufferedEmailQueue("I find that hard to believe.", "When? I don't know if I can", "What time are you thinking?")
	testBufferedEmailQueue("She says hi!", "Yeah its tomorrow. So we're good.", "Cool see you then!", "Bye!")
}
