package main

import "fmt"

/**
 * Message merepresentasikan struktur pesan teks sederhana dengan penerima dan isi pesan.
 * Konsep Go: struct yang dikirim by-value sebagai fondasi sebelum membandingkannya dengan pointer.
 */
type Message struct {
	Recipient string
	Text      string
}

/**
 * sendMessage mencetak nama penerima dan isi pesan dari salinan struct Message.
 * Konsep Go: pass-by-value pada parameter struct di Go.
 */
func sendMessage(pesan Message) {
	// Mengakses field struct secara langsung tanpa dereference pointer.
	fmt.Printf("To: %v\n", pesan.Recipient)
	fmt.Printf("Message: %v\n", pesan.Text)
}

/**
 * testSendMessage membentuk instance Message lalu mengirimkannya ke sendMessage
 * diikuti garis pemisah output.
 */
func testSendMessage(penerima string, isiPesan string) {
	pesan := Message{Recipient: penerima, Text: isiPesan}
	sendMessage(pesan)
	fmt.Println("=====================================")
}

/**
 * runPointersIntroExercise menjalankan beberapa kasus uji pengiriman pesan
 * sebagai pengantar konsep memori dan pointer.
 */
func runPointersIntroExercise() {
	testSendMessage("Lane", "Textio is getting better everyday!")
	testSendMessage("Allan", "This pointer stuff is weird...")
	testSendMessage("Tiffany", "What time will you be home for dinner?")
}
