package main

import (
	"fmt"
	"sort"
)

const (
	catatanDihapus        = "user deleted"
	catatanTidakDitemukan = "user not found"
	catatanAdminDihapus   = "admin deleted"
)

/**
 * user merepresentasikan data akun pengguna beserta nomor telepon dan status admin
 * yang digunakan pada latihan pernyataan defer.
 */
type user struct {
	name   string
	number int
	admin  bool
}

/**
 * logAndDelete menghapus pengguna dari map secara tertunda menggunakan defer
 * sekaligus mengembalikan pesan log berdasarkan status keberadaan dan peran pengguna.
 */
func logAndDelete(daftarPengguna map[string]user, namaPengguna string) (pesanLog string) {
	// defer menunda eksekusi delete hingga tepat sebelum fungsi logAndDelete selesai mengembalikan nilai.
	defer delete(daftarPengguna, namaPengguna)

	penggunaDitemukan, tersedia := daftarPengguna[namaPengguna]

	if !tersedia {
		return catatanTidakDitemukan
	}

	if penggunaDitemukan.admin {
		return catatanAdminDihapus
	}

	return catatanDihapus
}

/**
 * testDefer menjalankan pengujian logAndDelete untuk satu nama pengguna dan
 * mencetak hasil log penghapusannya.
 */
func testDefer(daftarPengguna map[string]user, namaPengguna string) {
	fmt.Printf("Attempting to delete %s...\n", namaPengguna)
	defer fmt.Println("====================================")
	pesanLog := logAndDelete(daftarPengguna, namaPengguna)
	fmt.Println("Log:", pesanLog)
}

/**
 * runDeferExercise mendemonstrasikan penggunaan defer untuk memastikan penghapusan
 * data pengguna selalu berjalan pada setiap jalur return fungsi.
 */
func runDeferExercise() {
	daftarPengguna := map[string]user{
		"john": {
			name:   "john",
			number: 18965554631,
			admin:  true,
		},
		"elon": {
			name:   "elon",
			number: 19875556452,
			admin:  true,
		},
		"breanna": {
			name:   "breanna",
			number: 98575554231,
			admin:  false,
		},
		"kade": {
			name:   "kade",
			number: 10765557221,
			admin:  false,
		},
	}

	fmt.Println("Initial users:")
	daftarNamaTerurut := []string{}

	for namaPengguna := range daftarPengguna {
		daftarNamaTerurut = append(daftarNamaTerurut, namaPengguna)
	}

	// Mengurutkan kunci map agar urutan output selalu konsisten.
	sort.Strings(daftarNamaTerurut)

	for _, namaPengguna := range daftarNamaTerurut {
		fmt.Println(" -", namaPengguna)
	}

	fmt.Println("====================================")

	testDefer(daftarPengguna, "john")
	testDefer(daftarPengguna, "santa")
	testDefer(daftarPengguna, "kade")

	fmt.Println("Final users:")
	daftarNamaTerurut = []string{}

	for namaPengguna := range daftarPengguna {
		daftarNamaTerurut = append(daftarNamaTerurut, namaPengguna)
	}

	sort.Strings(daftarNamaTerurut)

	for _, namaPengguna := range daftarNamaTerurut {
		fmt.Println(" -", namaPengguna)
	}

	fmt.Println("====================================")
}
