package main

import (
	"fmt"
	"time"
)

/**
 * playPingPong mengoordinasikan dua goroutine (pinger dan ponger) yang saling bertukar
 * sinyal melalui dua unbuffered channel hingga seluruh putaran selesai.
 */
func playPingPong(jumlahPing int) {
	saluranPing := make(chan struct{})
	saluranPong := make(chan struct{})

	// Menjalankan ponger di goroutine terpisah agar siap membalas setiap sinyal ping.
	go runPonger(saluranPing, saluranPong)
	runPinger(saluranPing, saluranPong, jumlahPing)
}

/**
 * runPinger mengirim sejumlah jumlahPing sinyal ke saluranPing dengan jeda eksponensial,
 * menutup saluranPing setelah selesai, lalu membaca seluruh balasan dari saluranPong.
 */
func runPinger(saluranPing, saluranPong chan struct{}, jumlahPing int) {
	go func() {
		durasiJeda := 10 * time.Millisecond

		for indeks := 0; indeks < jumlahPing; indeks++ {
			fmt.Println("ping", indeks, "sent")
			saluranPing <- struct{}{}
			time.Sleep(durasiJeda)
			durasiJeda *= 2
		}

		close(saluranPing)
	}()

	indeksPong := 0

	for range saluranPong {
		fmt.Println("pong", indeksPong, "got")
		indeksPong++
	}

	fmt.Println("pongs done")
}

/**
 * runPonger menerima sinyal dari saluranPing dan langsung membalas ke saluranPong
 * hingga saluranPing ditutup, lalu menutup saluranPong untuk mengakhiri permainan.
 */
func runPonger(saluranPing, saluranPong chan struct{}) {
	indeksPing := 0

	for range saluranPing {
		fmt.Println("ping", indeksPing, "got", "pong", indeksPing, "sent")
		saluranPong <- struct{}{}
		indeksPing++
	}

	fmt.Println("pings done")
	close(saluranPong)
}

/**
 * testPingPong menjalankan satu ronde permainan ping-pong dengan jumlah pantulan tertentu.
 */
func testPingPong(jumlahPing int) {
	fmt.Println("Starting game...")
	playPingPong(jumlahPing)
	fmt.Println("===== Game over =====")
}

/**
 * runChannelsPracticeExercise menjalankan tiga ronde simulasi ping-pong
 * untuk melatih koordinasi dua arah antar-goroutine dengan channel.
 */
func runChannelsPracticeExercise() {
	testPingPong(4)
	testPingPong(3)
	testPingPong(2)
}
