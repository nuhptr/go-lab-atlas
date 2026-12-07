package main

import "fmt"

/**
 * addEmailsToQueue memasukkan seluruh daftar email ke dalam buffered channel
 * berkapasitas sesuai panjang slice sehingga pengiriman tidak memblokir meski belum ada pembaca.
 */
func addEmailsToQueue(daftarEmail []string) chan string {
	// Membuat buffered channel dengan kapasitas len(daftarEmail) agar semua email langsung muat di buffer.
	saluranAntreanEmail := make(chan string, len(daftarEmail))

	for _, isiEmail := range daftarEmail {
		saluranAntreanEmail <- isiEmail
	}

	return saluranAntreanEmail
}

/**
 * sendQueuedEmails membaca sejumlah ukuranBatch pesan email dari channel antrean
 * dan menampilkannya sebagai simulasi pengiriman.
 */
func sendQueuedEmails(ukuranBatch int, saluranEmail chan string) {
	for indeks := 0; indeks < ukuranBatch; indeks++ {
		isiEmail := <-saluranEmail
		fmt.Println("Sending email:", isiEmail)
	}
}

/**
 * testBufferedEmailQueue menguji proses memasukkan email ke buffered channel
 * lalu mengirim seluruh antrean secara berurutan.
 */
func testBufferedEmailQueue(daftarEmail ...string) {
	fmt.Printf("Adding %v emails to queue...\n", len(daftarEmail))
	saluranEmail := addEmailsToQueue(daftarEmail)
	fmt.Println("Sending emails...")
	sendQueuedEmails(len(daftarEmail), saluranEmail)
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
