package main

import (
	"errors"
	"fmt"
)

/**
 * directoryUser menyimpan informasi dasar pengguna berupa nama dan nomor telepon.
 * Konsep Go: struct sebagai tipe nilai (value) di dalam map.
 */
type directoryUser struct {
	name        string
	phoneNumber int
}

/**
 * getUserMap menggabungkan slice nama dan slice nomor telepon menjadi map
 * dengan nama sebagai kunci, atau mengembalikan error jika panjang keduanya berbeda.
 * Konsep Go: inisialisasi map dengan make(map[string]directoryUser) dan pengisian key-value.
 */
func getUserMap(names []string, phoneNumbers []int) (map[string]directoryUser, error) {
	// Mengalokasikan map kosong agar siap diisi tanpa panic nil map.
	users := make(map[string]directoryUser)

	if len(names) != len(phoneNumbers) {
		return nil, errors.New("invalid sizes")
	}

	for index := range names {
		name := names[index]
		// Menyimpan struct directoryUser ke dalam map menggunakan nama sebagai kunci.
		users[name] = directoryUser{
			name:        name,
			phoneNumber: phoneNumbers[index],
		}
	}

	return users, nil
}

/**
 * testGetUserMap menguji pembuatan map pengguna dan mencetak setiap entri
 * sesuai urutan slice nama, atau menampilkan error jika ukuran input tidak cocok.
 */
func testGetUserMap(names []string, phoneNumbers []int) {
	fmt.Println("Creating map...")
	defer fmt.Println("====================================")

	users, mapError := getUserMap(names, phoneNumbers)
	if mapError != nil {
		fmt.Println(mapError)

		return
	}

	for _, name := range names {
		fmt.Printf("key: %v, value:\n", name)
		fmt.Println(" - name:", users[name].name)
		fmt.Println(" - number:", users[name].phoneNumber)
	}
}

/**
 * runMapsIntroExercise menjalankan beberapa skenario pembuatan map pengguna
 * termasuk kasus valid dan kasus error ukuran slice tidak sesuai.
 */
func runMapsIntroExercise() {
	testGetUserMap(
		[]string{"John", "Bob", "Jill"},
		[]int{14355550987, 98765550987, 18265554567},
	)
	testGetUserMap(
		[]string{"John", "Bob"},
		[]int{14355550987, 98765550987, 18265554567},
	)
	testGetUserMap(
		[]string{"George", "Sally", "Rich", "Sue"},
		[]int{20955559812, 38385550982, 48265554567, 16045559873},
	)
}
