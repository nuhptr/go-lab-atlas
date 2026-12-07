package main

import (
	"fmt"
	"time"
)

/**
 * emailRecord merepresentasikan isi dan tanggal pengiriman email untuk latihan
 * penyaringan email lama menggunakan unbuffered channel.
 */
type emailRecord struct {
	body string
	date time.Time
}

/**
 * filterOldEmails mengevaluasi setiap email pada goroutine terpisah lalu mengirim hasil
 * boolean ke unbuffered channel. Menjalankan pengirim di goroutine mencegah deadlock
 * saat goroutine utama membaca hasil secara berurutan.
 */
func filterOldEmails(daftarEmail []emailRecord) {
	saluranEmailLama := make(chan bool)

	// Pengiriman ke unbuffered channel dilakukan di goroutine terpisah agar tidak memblokir pembaca di goroutine utama.
	go func() {
		for _, emailSaatIni := range daftarEmail {
			if emailSaatIni.date.Before(time.Date(2020, 0, 0, 0, 0, 0, 0, time.UTC)) {
				saluranEmailLama <- true
				continue
			}

			saluranEmailLama <- false
		}
	}()

	apakahLama := <-saluranEmailLama
	fmt.Println("email 1 is old:", apakahLama)

	apakahLama = <-saluranEmailLama
	fmt.Println("email 2 is old:", apakahLama)

	apakahLama = <-saluranEmailLama
	fmt.Println("email 3 is old:", apakahLama)
}

/**
 * testFilterOldEmails menjalankan filterOldEmails untuk satu kumpulan email
 * dan mencetak garis pemisah di akhir output.
 */
func testFilterOldEmails(daftarEmail []emailRecord) {
	filterOldEmails(daftarEmail)
	fmt.Println("==========================================")
}

/**
 * runChannelsDeadlockExercise menjalankan empat kumpulan data email untuk
 * memperlihatkan pola pengirim-penerima channel bebas deadlock.
 */
func runChannelsDeadlockExercise() {
	testFilterOldEmails([]emailRecord{
		{
			body: "Are you going to make it?",
			date: time.Date(2019, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "I need a break",
			date: time.Date(2021, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "What were you thinking?",
			date: time.Date(2022, 0, 0, 0, 0, 0, 0, time.UTC),
		},
	})

	testFilterOldEmails([]emailRecord{
		{
			body: "Yo are you okay?",
			date: time.Date(2018, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "Have you heard of that website Boot.dev?",
			date: time.Date(2017, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "It's awesome honestly.",
			date: time.Date(2016, 0, 0, 0, 0, 0, 0, time.UTC),
		},
	})

	testFilterOldEmails([]emailRecord{
		{
			body: "Today is the day!",
			date: time.Date(2019, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "What do you want for lunch?",
			date: time.Date(2021, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "Why are you the way that you are?",
			date: time.Date(2022, 0, 0, 0, 0, 0, 0, time.UTC),
		},
	})

	testFilterOldEmails([]emailRecord{
		{
			body: "Did we do it?",
			date: time.Date(2019, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "Letsa Go!",
			date: time.Date(2021, 0, 0, 0, 0, 0, 0, time.UTC),
		},
		{
			body: "Okay...?",
			date: time.Date(2022, 0, 0, 0, 0, 0, 0, time.UTC),
		},
	})
}
