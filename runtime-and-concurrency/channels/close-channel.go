package main

import (
	"fmt"
	"time"
)

/**
 * countReports menjumlahkan seluruh angka laporan yang masuk melalui saluranJumlahLaporan
 * hingga channel ditutup oleh pengirim (ditandai dengan masihTerbuka == false).
 */
func countReports(saluranJumlahLaporan chan int) int {
	totalLaporan := 0

	for {
		// Menggunakan comma-ok idiom untuk mendeteksi apakah channel sudah ditutup.
		jumlahTerkirim, masihTerbuka := <-saluranJumlahLaporan
		if !masihTerbuka {
			break
		}

		totalLaporan += jumlahTerkirim
	}

	return totalLaporan
}

/**
 * sendReports mengirim jumlah laporan per batch ke saluranLaporan lalu memanggil close()
 * setelah seluruh batch terkirim agar penerima tahu tidak ada data lagi.
 */
func sendReports(jumlahBatch int, saluranLaporan chan int) {
	for indeks := 0; indeks < jumlahBatch; indeks++ {
		jumlahLaporan := indeks*23 + 32%17
		saluranLaporan <- jumlahLaporan
		fmt.Printf("Sent batch of %v reports\n", jumlahLaporan)
		time.Sleep(time.Millisecond * 15)
	}

	// Hanya pengirim yang seharusnya menutup channel setelah seluruh data selesai dikirim.
	close(saluranLaporan)
}

/**
 * testCountReports menjalankan goroutine pengirim laporan dan menghitung total laporan
 * hingga channel ditutup.
 */
func testCountReports(jumlahBatch int) {
	saluranJumlahLaporan := make(chan int)
	go sendReports(jumlahBatch, saluranJumlahLaporan)

	fmt.Println("Start counting...")
	totalLaporan := countReports(saluranJumlahLaporan)
	fmt.Printf("%v reports sent!\n", totalLaporan)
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
