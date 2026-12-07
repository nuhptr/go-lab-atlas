package main

import (
	"fmt"
	"time"
)

/**
 * playPingPong mengoordinasikan dua goroutine (pinger dan ponger) yang saling bertukar
 * sinyal melalui dua unbuffered channel hingga seluruh putaran selesai.
 */
func playPingPong(pingCount int) {
	pingChannel := make(chan struct{})
	pongChannel := make(chan struct{})

	// Menjalankan ponger di goroutine terpisah agar siap membalas setiap sinyal ping.
	go runPonger(pingChannel, pongChannel)
	runPinger(pingChannel, pongChannel, pingCount)
}

/**
 * runPinger mengirim sejumlah pingCount sinyal ke pingChannel dengan jeda eksponensial,
 * menutup pingChannel setelah selesai, lalu membaca seluruh balasan dari pongChannel.
 */
func runPinger(pingChannel, pongChannel chan struct{}, pingCount int) {
	go func() {
		sleepDuration := 10 * time.Millisecond

		for index := 0; index < pingCount; index++ {
			fmt.Println("ping", index, "sent")
			pingChannel <- struct{}{}
			time.Sleep(sleepDuration)
			sleepDuration *= 2
		}

		close(pingChannel)
	}()

	pongIndex := 0

	for range pongChannel {
		fmt.Println("pong", pongIndex, "got")
		pongIndex++
	}

	fmt.Println("pongs done")
}

/**
 * runPonger menerima sinyal dari pingChannel dan langsung membalas ke pongChannel
 * hingga pingChannel ditutup, lalu menutup pongChannel untuk mengakhiri permainan.
 */
func runPonger(pingChannel, pongChannel chan struct{}) {
	pingIndex := 0

	for range pingChannel {
		fmt.Println("ping", pingIndex, "got", "pong", pingIndex, "sent")
		pongChannel <- struct{}{}
		pingIndex++
	}

	fmt.Println("pings done")
	close(pongChannel)
}

/**
 * testPingPong menjalankan satu ronde permainan ping-pong dengan jumlah pantulan tertentu.
 */
func testPingPong(pingCount int) {
	fmt.Println("Starting game...")
	playPingPong(pingCount)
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
