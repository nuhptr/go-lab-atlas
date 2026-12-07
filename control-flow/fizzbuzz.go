package main

import "fmt"

/**
 * printFizzBuzz mencetak angka 1 hingga 100 dengan aturan FizzBuzz:
 * kelipatan 3 dan 5 mencetak "fizzbuzz", kelipatan 3 mencetak "fizz",
 * kelipatan 5 mencetak "buzz", dan selainnya mencetak angkanya sendiri.
 */
func printFizzBuzz() {
	// Melakukan iterasi dari 1 sampai 100 inklusif menggunakan operator modulo (%).
	for number := 1; number < 101; number++ {
		if number%3 == 0 && number%5 == 0 {
			fmt.Println("fizzbuzz")
		} else if number%3 == 0 {
			fmt.Println("fizz")
		} else if number%5 == 0 {
			fmt.Println("buzz")
		} else {
			fmt.Println(number)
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
