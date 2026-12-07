package main

import (
	"fmt"
	"time"
)

/**
 * concurrentFibonacci mencetak deret Fibonacci sebanyak jumlahTarget angka secara konkuren
 * dengan menggunakan for-range pada channel hingga channel ditutup oleh produser.
 */
func concurrentFibonacci(jumlahTarget int) {
	saluranFibonacci := make(chan int)
	go generateFibonacci(jumlahTarget, saluranFibonacci)

	// Loop for-range pada channel otomatis berhenti saat saluranFibonacci ditutup.
	for nilaiFibonacci := range saluranFibonacci {
		fmt.Println(nilaiFibonacci)
	}
}

/**
 * generateFibonacci menghasilkan deret Fibonacci sebanyak jumlahTarget dan mengirimkannya
 * ke saluranFibonacci, lalu menutup channel saat deret selesai dibuat.
 */
func generateFibonacci(jumlahTarget int, saluranFibonacci chan int) {
	angkaSaatIni, angkaBerikutnya := 0, 1

	for indeks := 0; indeks < jumlahTarget; indeks++ {
		saluranFibonacci <- angkaSaatIni
		angkaSaatIni, angkaBerikutnya = angkaBerikutnya, angkaSaatIni+angkaBerikutnya
		time.Sleep(time.Millisecond * 2)
	}

	close(saluranFibonacci)
}

/**
 * testConcurrentFibonacci menjalankan concurrentFibonacci untuk jumlah angka tertentu
 * dan mencetak pemisah di akhir.
 */
func testConcurrentFibonacci(jumlahTarget int) {
	fmt.Printf("Printing %v numbers...\n", jumlahTarget)
	concurrentFibonacci(jumlahTarget)
	fmt.Println("==============================")
}

/**
 * runRangeChannelExercise menjalankan empat pengujian iterasi channel dengan for-range
 * menggunakan deret Fibonacci.
 */
func runRangeChannelExercise() {
	testConcurrentFibonacci(10)
	testConcurrentFibonacci(5)
	testConcurrentFibonacci(20)
	testConcurrentFibonacci(13)
}
