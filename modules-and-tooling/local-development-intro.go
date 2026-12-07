package main

import "fmt"

/**
 * printServerStatus mencetak pesan status server ke terminal.
 * Fungsi ini digunakan pada latihan pengenalan pengembangan lokal untuk
 * memverifikasi bahwa lingkungan Go dan perintah go run berjalan dengan benar.
 */
func printServerStatus(pesanStatus string) {
	// Menampilkan teks status server ke output standar.
	fmt.Println(pesanStatus)
}

/**
 * runLocalDevelopmentIntroExercise menjalankan simulasi awal dan akhir
 * siklus hidup server Mailio sebagai latihan dasar menjalankan program Go secara lokal.
 */
func runLocalDevelopmentIntroExercise() {
	printServerStatus("starting Mailio server")
	printServerStatus("stopping Mailio server")
}
