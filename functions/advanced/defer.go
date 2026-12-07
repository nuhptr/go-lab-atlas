package main

import (
	"fmt"
	"sort"
)

const (
	logDeleted  = "user deleted"
	logNotFound = "user not found"
	logAdmin    = "admin deleted"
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
func logAndDelete(users map[string]user, name string) (logMessage string) {
	// defer menunda eksekusi delete hingga tepat sebelum fungsi logAndDelete selesai mengembalikan nilai.
	defer delete(users, name)

	foundUser, exists := users[name]

	if !exists {
		return logNotFound
	}

	if foundUser.admin {
		return logAdmin
	}

	return logDeleted
}

/**
 * testDefer menjalankan pengujian logAndDelete untuk satu nama pengguna dan
 * mencetak hasil log penghapusannya.
 */
func testDefer(users map[string]user, name string) {
	fmt.Printf("Attempting to delete %s...\n", name)
	defer fmt.Println("====================================")
	logMessage := logAndDelete(users, name)
	fmt.Println("Log:", logMessage)
}

/**
 * runDeferExercise mendemonstrasikan penggunaan defer untuk memastikan penghapusan
 * data pengguna selalu berjalan pada setiap jalur return fungsi.
 */
func runDeferExercise() {
	users := map[string]user{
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
	usersSorted := []string{}

	for name := range users {
		usersSorted = append(usersSorted, name)
	}

	// Mengurutkan kunci map agar urutan output selalu konsisten.
	sort.Strings(usersSorted)

	for _, name := range usersSorted {
		fmt.Println(" -", name)
	}

	fmt.Println("====================================")

	testDefer(users, "john")
	testDefer(users, "santa")
	testDefer(users, "kade")

	fmt.Println("Final users:")
	usersSorted = []string{}

	for name := range users {
		usersSorted = append(usersSorted, name)
	}

	sort.Strings(usersSorted)

	for _, name := range usersSorted {
		fmt.Println(" -", name)
	}

	fmt.Println("====================================")
}
