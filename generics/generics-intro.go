package main

import "fmt"

/**
 * getLastItem mengambil elemen terakhir dari slice bertipe generik ItemType.
 * Jika slice kosong, fungsi mengembalikan zero value dari tipe ItemType tanpa panic.
 */
func getLastItem[ItemType any](daftarItem []ItemType) ItemType {
	if len(daftarItem) == 0 {
		// Mendeklarasikan zero value untuk tipe generik ItemType saat slice kosong.
		var nilaiKosong ItemType

		return nilaiKosong
	}

	return daftarItem[len(daftarItem)-1]
}

/**
 * emailItem merepresentasikan data pesan email untuk menguji fungsi generik getLastItem.
 */
type emailItem struct {
	message        string
	senderEmail    string
	recipientEmail string
}

/**
 * paymentItem merepresentasikan data transaksi pembayaran untuk menguji fungsi generik getLastItem
 * dengan tipe struct yang berbeda.
 */
type paymentItem struct {
	amount         int
	senderEmail    string
	recipientEmail string
}

/**
 * testGetLastItem menampilkan seluruh elemen slice beserta elemen terakhir yang dihasilkan
 * oleh fungsi generik getLastItem.
 */
func testGetLastItem[ItemType any](daftarItem []ItemType, deskripsiItem string) {
	itemTerakhir := getLastItem(daftarItem)
	fmt.Printf("Getting last %v from slice of length: %v\n", deskripsiItem, len(daftarItem))

	for indeks, itemSaatIni := range daftarItem {
		fmt.Printf("Item #%v: %v\n", indeks+1, itemSaatIni)
	}

	fmt.Printf("Last item in list: %v\n", itemTerakhir)
	fmt.Println(" --- ")
}

/**
 * runGenericsIntroExercise menjalankan pengujian getLastItem pada slice kosong,
 * slice emailItem, dan slice paymentItem.
 */
func runGenericsIntroExercise() {
	testGetLastItem([]emailItem{}, "email")

	testGetLastItem([]emailItem{
		{
			message:        "Hi Margo",
			senderEmail:    "janet@example.com",
			recipientEmail: "margo@example.com",
		},
		{
			message:        "Hey Margo I really wanna chat",
			senderEmail:    "janet@example.com",
			recipientEmail: "margo@example.com",
		},
		{
			message:        "ANSWER ME",
			senderEmail:    "janet@example.com",
			recipientEmail: "margo@example.com",
		},
	}, "email")

	testGetLastItem([]paymentItem{
		{
			amount:         5,
			senderEmail:    "jane@example.com",
			recipientEmail: "sally@example.com",
		},
		{
			amount:         25,
			senderEmail:    "jane@example.com",
			recipientEmail: "mark@example.com",
		},
		{
			amount:         1,
			senderEmail:    "jane@example.com",
			recipientEmail: "sally@example.com",
		},
		{
			amount:         16,
			senderEmail:    "jane@example.com",
			recipientEmail: "margo@example.com",
		},
	}, "payment")
}
