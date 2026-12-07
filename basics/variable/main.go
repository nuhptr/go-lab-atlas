package main

/**
 * main menjadi titik masuk utama (entrypoint) untuk menjalankan latihan
 * variabel dan tipe data dasar di dalam folder basics/variable.
 */
func main() {
	// Menjalankan latihan zero value dari berbagai tipe data dasar Go.
	runTypesExercise()
	runShortDeclarationExercise()
	runTypeInferenceExercise()
	runSameLineDeclarationExercise()
	runTypeSizesExercise()
	runConstantsExercise()

	println("------------------")
	runComputedConstantExercise()
	runFormattingStringExercise()
}
