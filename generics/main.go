package main

import "fmt"

/**
 * main menjadi titik masuk utama untuk menjalankan seluruh latihan pada modul
 * generics mengenai type parameters, type constraints, dan parametric constraints di Go.
 */
func main() {
	fmt.Println("=== Latihan 1: Pengenalan Generics ===")
	runGenericsIntroExercise()

	fmt.Println("\n=== Latihan 2: Type Constraints pada Generics ===")
	runConstraintsExercise()

	fmt.Println("\n=== Latihan 3: Parametric Constraints pada Interface ===")
	runParametricConstraintsExercise()
}
