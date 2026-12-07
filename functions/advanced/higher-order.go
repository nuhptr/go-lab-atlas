package main

import "fmt"

/**
 * getFormattedMessages menerapkan fungsi formatter ke setiap pesan di dalam slice
 * sebagai contoh higher-order function yang menerima fungsi lain sebagai parameter.
 */
func getFormattedMessages(messages []string, formatter func(string) string) []string {
	formattedMessages := []string{}

	// Memanggil fungsi formatter untuk setiap elemen pesan dan menyimpan hasilnya ke slice baru.
	for _, message := range messages {
		formattedMessages = append(formattedMessages, formatter(message))
	}

	return formattedMessages
}

/**
 * addSignature menambahkan tanda tangan penutup di akhir pesan.
 */
func addSignature(message string) string {
	return message + " Kind regards."
}

/**
 * addGreeting menambahkan salam pembuka di awal pesan.
 */
func addGreeting(message string) string {
	return "Hello! " + message
}

/**
 * testHigherOrder menjalankan pengujian getFormattedMessages dengan formatter tertentu
 * dan mencetak perbandingan pesan asli dengan hasil formatnya.
 */
func testHigherOrder(messages []string, formatter func(string) string) {
	// defer memastikan garis pemisah selalu dicetak saat fungsi testHigherOrder selesai.
	defer fmt.Println("====================================")

	formattedMessages := getFormattedMessages(messages, formatter)

	if len(formattedMessages) != len(messages) {
		fmt.Println("The number of messages returned is incorrect.")

		return
	}

	for index, message := range messages {
		formatted := formattedMessages[index]
		fmt.Printf(" * %s -> %s\n", message, formatted)
	}
}

/**
 * runHigherOrderExercise menjalankan latihan higher-order function dengan dua
 * fungsi formatter berbeda: addSignature dan addGreeting.
 */
func runHigherOrderExercise() {
	testHigherOrder([]string{
		"Thanks for getting back to me.",
		"Great to see you again.",
		"I would love to hang out this weekend.",
		"Got any hot stock tips?",
	}, addSignature)
	testHigherOrder([]string{
		"Thanks for getting back to me.",
		"Great to see you again.",
		"I would love to hang out this weekend.",
		"Got any hot stock tips?",
	}, addGreeting)
}
