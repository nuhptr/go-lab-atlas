package main

import "fmt"

/**
 * createMatrix membentuk matriks perkalian dua dimensi berukuran rows x columns
 * di mana setiap sel berisi hasil perkalian indeks baris dan kolom.
 * Konsep Go: slice di dalam slice ([][]int) untuk merepresentasikan struktur 2D.
 */
func createMatrix(rows, columns int) [][]int {
	matrix := [][]int{}

	for rowIndex := 0; rowIndex < rows; rowIndex++ {
		// Membuat slice baru untuk menampung elemen pada baris saat ini.
		row := []int{}

		for columnIndex := 0; columnIndex < columns; columnIndex++ {
			row = append(row, rowIndex*columnIndex)
		}

		// Menambahkan baris yang sudah terisi ke dalam matriks utama.
		matrix = append(matrix, row)
	}

	return matrix
}

/**
 * testCreateMatrix mencetak hasil matriks dua dimensi per baris
 * untuk berbagai ukuran dimensi.
 */
func testCreateMatrix(rows, columns int) {
	fmt.Printf("Creating %v x %v matrix...\n", rows, columns)
	matrix := createMatrix(rows, columns)

	for rowIndex := 0; rowIndex < len(matrix); rowIndex++ {
		fmt.Println(matrix[rowIndex])
	}

	fmt.Println("===== END REPORT =====")
}

/**
 * runMatrixSlicesExercise menjalankan skenario pembuatan matriks dua dimensi
 * dengan beberapa ukuran berbeda.
 */
func runMatrixSlicesExercise() {
	testCreateMatrix(3, 3)
	testCreateMatrix(5, 5)
	testCreateMatrix(10, 10)
	testCreateMatrix(15, 15)
}
