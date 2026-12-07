package main

import "fmt"

/**
 * bulkSend menghitung total biaya pengiriman pesan secara massal menggunakan
 * perulangan for klasik dengan kenaikan biaya tambahan di setiap pesan berikutnya.
 */
func bulkSend(messageCount int) float64 {
	totalCost := 0.0

	// Setiap pesan memiliki biaya dasar 1.0 ditambah biaya tambahan 0.01 kali urutan indeksnya.
	for index := 0; index < messageCount; index++ {
		totalCost += 1 + (float64(index) * 0.01)
	}

	return totalCost
}

/**
 * testBulkSend menjalankan pengujian fungsi bulkSend dan menampilkan total
 * biaya pengiriman yang sudah diformat dua angka di belakang koma.
 */
func testBulkSend(messageCount int) {
	fmt.Printf("Sending %v messages\n", messageCount)
	cost := bulkSend(messageCount)
	fmt.Printf("Bulk send complete! Cost = %.2f\n", cost)
	fmt.Println("===============================================================")
}

/**
 * runLoopsIntroExercise menjalankan seluruh skenario latihan pengenalan
 * perulangan for di Go dengan beberapa jumlah pesan yang berbeda.
 */
func runLoopsIntroExercise() {
	testBulkSend(10)
	testBulkSend(20)
	testBulkSend(30)
	testBulkSend(40)
	testBulkSend(50)
}
