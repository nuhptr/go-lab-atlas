package main

import (
	"fmt"
	"time"
)

/**
 * saveBackups memantau sinyal ticker snapshot dan sinyal batas waktu penyimpanan.
 * Cabang default pada select membuat pembacaan bersifat non-blocking sehingga program
 * tetap melakukan pekerjaan tunggu sambil menanti sinyal waktu berikutnya.
 */
func saveBackups(penghitungSnapshot, batasWaktuSimpan <-chan time.Time) {
	for {
		select {
		case <-penghitungSnapshot:
			takeSnapshot()
		case <-batasWaktuSimpan:
			saveSnapshot()

			return
		default:
			// Cabang default dieksekusi segera jika belum ada channel yang siap mengirim sinyal.
			waitForData()
			time.Sleep(50 * time.Millisecond)
		}
	}
}

/**
 * takeSnapshot mencetak pesan ketika cadangan berkala (snapshot) diambil.
 */
func takeSnapshot() {
	fmt.Println("Taking a backup snapshot...")
}

/**
 * saveSnapshot mencetak pesan ketika seluruh cadangan selesai disimpan.
 */
func saveSnapshot() {
	fmt.Println("All backups saved!")
}

/**
 * waitForData mencetak pesan saat belum ada event ticker maupun batas waktu yang aktif.
 */
func waitForData() {
	fmt.Println("Nothing to do, waiting...")
}

/**
 * testSaveBackups membuat ticker berkala dan timer batas akhir menggunakan rasio waktu
 * yang proporsional lalu menjalankan saveBackups hingga selesai.
 */
func testSaveBackups() {
	// Menggunakan time.NewTicker dengan defer Stop() untuk menghindari kebocoran resource ticker.
	penghitungWaktu := time.NewTicker(80 * time.Millisecond)
	defer penghitungWaktu.Stop()

	batasWaktuSimpan := time.After(280 * time.Millisecond)
	saveBackups(penghitungWaktu.C, batasWaktuSimpan)
	fmt.Println("===========================")
}

/**
 * runSelectDefaultExercise menjalankan simulasi backup berkala untuk mendemonstrasikan
 * select dengan cabang default, time.Ticker, dan time.After.
 */
func runSelectDefaultExercise() {
	testSaveBackups()
}
