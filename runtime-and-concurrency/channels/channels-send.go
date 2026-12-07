package main

import (
	"fmt"
	"time"
)

/**
 * waitForDatabases memblokir eksekusi hingga sejumlah databaseCount sinyal struct{}
 * diterima melalui databaseChannel sebagai tanda seluruh database sudah siap.
 */
func waitForDatabases(databaseCount int, databaseChannel chan struct{}) {
	for index := 0; index < databaseCount; index++ {
		// Menerima sinyal token kosong (struct{}) tanpa alokasi memori tambahan.
		<-databaseChannel
	}
}

/**
 * getDatabasesChannel membuat unbuffered channel sinyal dan meluncurkan goroutine
 * yang mengirim sinyal setiap kali satu database berhasil online.
 */
func getDatabasesChannel(databaseCount int) chan struct{} {
	databaseChannel := make(chan struct{})

	go func() {
		for index := 0; index < databaseCount; index++ {
			databaseChannel <- struct{}{}
			fmt.Printf("Database %v is online\n", index+1)
		}
	}()

	return databaseChannel
}

/**
 * testWaitForDatabases menjalankan simulasi menunggu kesiapan sejumlah database
 * lalu memastikan pesan status terakhir tercetak sebelum melanjutkan.
 */
func testWaitForDatabases(databaseCount int) {
	databaseChannel := getDatabasesChannel(databaseCount)
	fmt.Printf("Waiting for %v databases...\n", databaseCount)
	waitForDatabases(databaseCount, databaseChannel)
	// Memberi jeda singkat agar goroutine sempat mencetak pesan database terakhir.
	time.Sleep(time.Millisecond * 10)
	fmt.Println("All databases are online!")
	fmt.Println("=====================================")
}

/**
 * runChannelsSendExercise menjalankan pengujian sinkronisasi kesiapan database
 * dengan jumlah instance yang bervariasi.
 */
func runChannelsSendExercise() {
	testWaitForDatabases(3)
	testWaitForDatabases(4)
	testWaitForDatabases(5)
}
