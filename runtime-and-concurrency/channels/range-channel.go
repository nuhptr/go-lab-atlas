package main

import (
	"fmt"
	"time"
)

/**
 * concurrentFibonacci mencetak deret Fibonacci sebanyak targetCount angka secara konkuren
 * dengan menggunakan for-range pada channel hingga channel ditutup oleh produser.
 */
func concurrentFibonacci(targetCount int) {
	fibonacciChannel := make(chan int)
	go generateFibonacci(targetCount, fibonacciChannel)

	// Loop for-range pada channel otomatis berhenti saat fibonacciChannel ditutup.
	for fibonacciValue := range fibonacciChannel {
		fmt.Println(fibonacciValue)
	}
}

/**
 * generateFibonacci menghasilkan deret Fibonacci sebanyak targetCount dan mengirimkannya
 * ke fibonacciChannel, lalu menutup channel saat deret selesai dibuat.
 */
func generateFibonacci(targetCount int, fibonacciChannel chan int) {
	currentNumber, nextNumber := 0, 1

	for index := 0; index < targetCount; index++ {
		fibonacciChannel <- currentNumber
		currentNumber, nextNumber = nextNumber, currentNumber+nextNumber
		time.Sleep(time.Millisecond * 2)
	}

	close(fibonacciChannel)
}

/**
 * testConcurrentFibonacci menjalankan concurrentFibonacci untuk jumlah angka tertentu
 * dan mencetak pemisah di akhir.
 */
func testConcurrentFibonacci(targetCount int) {
	fmt.Printf("Printing %v numbers...\n", targetCount)
	concurrentFibonacci(targetCount)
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
