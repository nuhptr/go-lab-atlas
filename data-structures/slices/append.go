package main

import "fmt"

/**
 * dailyCost merepresentasikan satu catatan biaya pada hari tertentu.
 * Konsep Go: struct sebagai elemen di dalam slice.
 */
type dailyCost struct {
	day   int
	value float64
}

/**
 * getCostsByDay mengelompokkan dan menjumlahkan daftar biaya ke dalam slice
 * di mana setiap indeks merepresentasikan nomor hari.
 * Konsep Go: pertumbuhan slice dinamis menggunakan fungsi bawaan append().
 */
func getCostsByDay(costs []dailyCost) []float64 {
	costsByDay := []float64{}

	for index := 0; index < len(costs); index++ {
		currentCost := costs[index]

		// Memperluas slice dengan nilai 0.0 sampai indeks hari tersedia.
		for currentCost.day >= len(costsByDay) {
			costsByDay = append(costsByDay, 0.0)
		}

		// Menambahkan nilai biaya ke bucket hari yang sesuai.
		costsByDay[currentCost.day] += currentCost.value
	}

	return costsByDay
}

/**
 * testCostsByDay menjalankan getCostsByDay dan menampilkan ringkasan total biaya
 * untuk setiap hari dari indeks 0 hingga hari terakhir.
 */
func testCostsByDay(costs []dailyCost) {
	fmt.Printf("Creating daily buckets for %v costs...\n", len(costs))
	costsByDay := getCostsByDay(costs)
	fmt.Println("Costs by day:")

	for index := 0; index < len(costsByDay); index++ {
		fmt.Printf(" - Day %v: %.2f\n", index, costsByDay[index])
	}

	fmt.Println("===== END REPORT =====")
}

/**
 * runAppendExercise menjalankan beberapa skenario pengelompokan biaya harian
 * untuk mendemonstrasikan penggunaan append() pada slice dinamis.
 */
func runAppendExercise() {
	testCostsByDay([]dailyCost{
		{day: 0, value: 1.0},
		{day: 1, value: 2.0},
		{day: 1, value: 3.1},
		{day: 2, value: 2.5},
		{day: 3, value: 3.6},
		{day: 3, value: 2.7},
		{day: 4, value: 3.34},
	})
	testCostsByDay([]dailyCost{
		{day: 0, value: 1.0},
		{day: 10, value: 2.0},
		{day: 3, value: 3.1},
		{day: 2, value: 2.5},
		{day: 1, value: 3.6},
		{day: 2, value: 2.7},
		{day: 4, value: 56.34},
		{day: 13, value: 2.34},
		{day: 28, value: 1.34},
		{day: 25, value: 2.34},
		{day: 30, value: 4.34},
	})
}
