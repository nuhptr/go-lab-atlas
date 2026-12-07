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
func getUserMap(daftarNama []string, daftarNomorTelepon []int) (map[string]directoryUser, error) {
	// Mengalokasikan map kosong agar siap diisi tanpa panic nil map.
	petaPengguna := make(map[string]directoryUser)

	if len(daftarNama) != len(daftarNomorTelepon) {
		return nil, errors.New("invalid sizes")
	}

	for indeks := range daftarNama {
		namaPengguna := daftarNama[indeks]
		// Menyimpan struct directoryUser ke dalam map menggunakan nama sebagai kunci.
		petaPengguna[namaPengguna] = directoryUser{
			name:        namaPengguna,
			phoneNumber: daftarNomorTelepon[indeks],
		}
	}

	return petaPengguna, nil
}

/**
 * testGetUserMap menguji pembuatan map pengguna dan mencetak setiap entri
 * sesuai urutan slice nama, atau menampilkan error jika ukuran input tidak cocok.
 */
func testGetUserMap(daftarNama []string, daftarNomorTelepon []int) {
	fmt.Println("Creating map...")
	defer fmt.Println("====================================")

	petaPengguna, galatPeta := getUserMap(daftarNama, daftarNomorTelepon)
	if galatPeta != nil {
		fmt.Println(galatPeta)

		return
	}

	for _, namaPengguna := range daftarNama {
		fmt.Printf("key: %v, value:\n", namaPengguna)
		fmt.Println(" - name:", petaPengguna[namaPengguna].name)
		fmt.Println(" - number:", petaPengguna[namaPengguna].phoneNumber)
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
