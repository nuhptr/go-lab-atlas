package main

import (
	"fmt"
	"time"
)

/**
 * sendNotificationMessage mengirimkan pesan dengan mencetak hasil pemanggilan
 * method getMessage dari tipe apa pun yang memenuhi interface notificationMessage.
 * Konsep Go: polimorfisme melalui parameter bertipe interface.
 */
func sendNotificationMessage(notifikasi notificationMessage) {
	// Memanggil method kontrak interface tanpa perlu mengetahui tipe konkretnya.
	fmt.Println(notifikasi.getMessage())
}

/**
 * notificationMessage mendefinisikan kontrak perilaku untuk setiap tipe pesan
 * yang dapat menghasilkan teks pesan siap kirim.
 * Konsep Go: deklarasi interface dan implementasi implisit (duck typing).
 */
type notificationMessage interface {
	getMessage() string
}

/**
 * birthdayMessage menyimpan data ucapan ulang tahun berupa waktu lahir dan nama penerima.
 * Konsep Go: struct konkret yang secara implisit memenuhi interface notificationMessage.
 */
type birthdayMessage struct {
	birthdayTime  time.Time
	recipientName string
}

/**
 * getMessage menyusun teks ucapan ulang tahun dengan format waktu RFC3339.
 * Konsep Go: implementasi method interface dengan value receiver.
 */
func (ucapanUlangTahun birthdayMessage) getMessage() string {
	return fmt.Sprintf("Hi %s, it is your birthday on %s", ucapanUlangTahun.recipientName, ucapanUlangTahun.birthdayTime.Format(time.RFC3339))
}

/**
 * sendingReport menyimpan ringkasan laporan pengiriman pesan beserta jumlah terkirim.
 * Konsep Go: struct konkret kedua yang juga memenuhi interface notificationMessage.
 */
type sendingReport struct {
	reportName    string
	numberOfSends int
}

/**
 * getMessage menyusun teks laporan pengiriman berdasarkan nama laporan dan total pengiriman.
 * Konsep Go: implementasi method interface dengan perilaku spesifik per tipe.
 */
func (laporanPengiriman sendingReport) getMessage() string {
	return fmt.Sprintf(`Your "%s" report is ready. You've sent %v messages.`, laporanPengiriman.reportName, laporanPengiriman.numberOfSends)
}

/**
 * testNotificationMessage menguji pengiriman pesan berbasis interface dan mencetak pembatas.
 * Konsep Go: fungsi helper generik terhadap kontrak interface.
 */
func testNotificationMessage(notifikasi notificationMessage) {
	sendNotificationMessage(notifikasi)
	fmt.Println("====================================")
}

/**
 * runInterfacesIntroExercise menjalankan latihan pengenalan interface dengan
 * melewatkan beberapa tipe struct berbeda ke fungsi yang menerima interface.
 */
func runInterfacesIntroExercise() {
	// Baik sendingReport maupun birthdayMessage dapat dilewatkan sebagai notificationMessage.
	testNotificationMessage(sendingReport{
		reportName:    "First Report",
		numberOfSends: 10,
	})
	testNotificationMessage(birthdayMessage{
		recipientName: "John Doe",
		birthdayTime:  time.Date(1994, 03, 21, 0, 0, 0, 0, time.UTC),
	})
	testNotificationMessage(sendingReport{
		reportName:    "First Report",
		numberOfSends: 10,
	})
	testNotificationMessage(birthdayMessage{
		recipientName: "Bill Deer",
		birthdayTime:  time.Date(1934, 05, 01, 0, 0, 0, 0, time.UTC),
	})
}
