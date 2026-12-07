package main

import "fmt"

/**
 * printFizzBuzz mencetak angka 1 hingga 100 dengan aturan FizzBuzz:
 * kelipatan 3 dan 5 mencetak "fizzbuzz", kelipatan 3 mencetak "fizz",
 * kelipatan 5 mencetak "buzz", dan selainnya mencetak angkanya sendiri.
 */
func printFizzBuzz() {
	// Melakukan iterasi dari 1 sampai 100 inklusif menggunakan operator modulo (%).
	for angka := 1; angka < 101; angka++ {
		if angka%3 == 0 && angka%5 == 0 {
			fmt.Println("fizzbuzz")
		} else if angka%3 == 0 {
			fmt.Println("fizz")
		} else if angka%5 == 0 {
			fmt.Println("buzz")
		} else {
			fmt.Println(angka)
		}
	}
}

/**
 * runFizzBuzzExercise menjalankan latihan klasik FizzBuzz menggunakan kombinasi
 * perulangan for dan percabangan if-else if-else.
 */
func runFizzBuzzExercise() {
	printFizzBuzz()
}
