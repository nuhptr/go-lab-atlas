package main

import (
	"fmt"
	"time"
)

/**
 * waitForDatabases memblokir eksekusi hingga sejumlah jumlahBasisData sinyal struct{}
 * diterima melalui saluranBasisData sebagai tanda seluruh database sudah siap.
 */
func waitForDatabases(jumlahBasisData int, saluranBasisData chan struct{}) {
	for indeks := 0; indeks < jumlahBasisData; indeks++ {
		// Menerima sinyal token kosong (struct{}) tanpa alokasi memori tambahan.
		<-saluranBasisData
	}
}

/**
 * getDatabasesChannel membuat unbuffered channel sinyal dan meluncurkan goroutine
 * yang mengirim sinyal setiap kali satu database berhasil online.
 */
func getDatabasesChannel(jumlahBasisData int) chan struct{} {
	saluranBasisData := make(chan struct{})

	go func() {
		for indeks := 0; indeks < jumlahBasisData; indeks++ {
			saluranBasisData <- struct{}{}
			fmt.Printf("Database %v is online\n", indeks+1)
		}
	}()

	return saluranBasisData
}

/**
 * testWaitForDatabases menjalankan simulasi menunggu kesiapan sejumlah database
 * lalu memastikan pesan status terakhir tercetak sebelum melanjutkan.
 */
func testWaitForDatabases(jumlahBasisData int) {
	saluranBasisData := getDatabasesChannel(jumlahBasisData)
	fmt.Printf("Waiting for %v databases...\n", jumlahBasisData)
	waitForDatabases(jumlahBasisData, saluranBasisData)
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
