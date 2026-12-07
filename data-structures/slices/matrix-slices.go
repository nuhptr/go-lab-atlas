package main

import "fmt"

/**
 * createMatrix membentuk matriks perkalian dua dimensi berukuran jumlahBaris x jumlahKolom
 * di mana setiap sel berisi hasil perkalian indeks baris dan kolom.
 * Konsep Go: slice di dalam slice ([][]int) untuk merepresentasikan struktur 2D.
 */
func createMatrix(jumlahBaris, jumlahKolom int) [][]int {
	matriks := [][]int{}

	for indeksBaris := 0; indeksBaris < jumlahBaris; indeksBaris++ {
		// Membuat slice baru untuk menampung elemen pada baris saat ini.
		baris := []int{}

		for indeksKolom := 0; indeksKolom < jumlahKolom; indeksKolom++ {
			baris = append(baris, indeksBaris*indeksKolom)
		}

		// Menambahkan baris yang sudah terisi ke dalam matriks utama.
		matriks = append(matriks, baris)
	}

	return matriks
}

/**
 * testCreateMatrix mencetak hasil matriks dua dimensi per baris
 * untuk berbagai ukuran dimensi.
 */
func testCreateMatrix(jumlahBaris, jumlahKolom int) {
	fmt.Printf("Creating %v x %v matrix...\n", jumlahBaris, jumlahKolom)
	matriks := createMatrix(jumlahBaris, jumlahKolom)

	for indeksBaris := 0; indeksBaris < len(matriks); indeksBaris++ {
		fmt.Println(matriks[indeksBaris])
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
