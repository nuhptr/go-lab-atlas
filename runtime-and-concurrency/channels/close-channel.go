package main

import (
	"fmt"
	"time"
)

/**
 * countReports menjumlahkan seluruh angka laporan yang masuk melalui sentCountChannel
 * hingga channel ditutup oleh pengirim (ditandai dengan isOpen == false).
 */
func countReports(sentCountChannel chan int) int {
	totalReports := 0

	for {
		// Menggunakan comma-ok idiom untuk mendeteksi apakah channel sudah ditutup.
		sentCount, isOpen := <-sentCountChannel
		if !isOpen {
			break
		}

		totalReports += sentCount
	}

	return totalReports
}

/**
 * sendReports mengirim jumlah laporan per batch ke reportChannel lalu memanggil close()
 * setelah seluruh batch terkirim agar penerima tahu tidak ada data lagi.
 */
func sendReports(batchCount int, reportChannel chan int) {
	for index := 0; index < batchCount; index++ {
		reportCount := index*23 + 32%17
		reportChannel <- reportCount
		fmt.Printf("Sent batch of %v reports\n", reportCount)
		time.Sleep(time.Millisecond * 15)
	}

	// Hanya pengirim yang seharusnya menutup channel setelah seluruh data selesai dikirim.
	close(reportChannel)
}

/**
 * testCountReports menjalankan goroutine pengirim laporan dan menghitung total laporan
 * hingga channel ditutup.
 */
func testCountReports(batchCount int) {
	sentCountChannel := make(chan int)
	go sendReports(batchCount, sentCountChannel)

	fmt.Println("Start counting...")
	totalReports := countReports(sentCountChannel)
	fmt.Printf("%v reports sent!\n", totalReports)
	fmt.Println("========================")
}

/**
 * runCloseChannelExercise menjalankan empat skenario pengiriman dan penutupan channel
 * dengan jumlah batch yang berbeda.
 */
func runCloseChannelExercise() {
	testCountReports(3)
	testCountReports(4)
	testCountReports(5)
	testCountReports(6)
}
