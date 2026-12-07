package main

import "fmt"

/**
 * main menjadi titik masuk utama untuk menjalankan seluruh latihan pada modul
 * channels mengenai goroutine, komunikasi antar-goroutine, buffering, select, dan sinkronisasi.
 */
func main() {
	fmt.Println("=== Latihan 1: Pengenalan Goroutine dan Konkurensi ===")
	runChannelsIntroExercise()

	fmt.Println("\n=== Latihan 2: Menghindari Deadlock pada Channel ===")
	runChannelsDeadlockExercise()

	fmt.Println("\n=== Latihan 3: Mengirim Sinyal melalui Channel ===")
	runChannelsSendExercise()

	fmt.Println("\n=== Latihan 4: Buffered Channel ===")
	runBufferedChannelsExercise()

	fmt.Println("\n=== Latihan 5: Menutup Channel (Close) ===")
	runCloseChannelExercise()

	fmt.Println("\n=== Latihan 6: Iterasi Channel dengan Range ===")
	runRangeChannelExercise()

	fmt.Println("\n=== Latihan 7: Multiplexing Channel dengan Select ===")
	runSelectChannelExercise()

	fmt.Println("\n=== Latihan 8: Select dengan Default Case dan Ticker ===")
	runSelectDefaultExercise()

	fmt.Println("\n=== Latihan 9: Praktik Ping-Pong dengan Channel ===")
	runChannelsPracticeExercise()
}
