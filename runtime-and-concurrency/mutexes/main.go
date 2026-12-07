package main

import "fmt"

/**
 * main menjadi titik masuk utama untuk menjalankan seluruh latihan pada modul
 * mutexes mengenai sinkronisasi akses data bersama menggunakan sync.Mutex dan sync.RWMutex.
 */
func main() {
	fmt.Println("=== Latihan 1: Sinkronisasi dengan Mutex ===")
	runMutexExercise()

	fmt.Println("\n=== Latihan 2: Sinkronisasi dengan RWMutex ===")
	runReadWriteMutexExercise()
}
