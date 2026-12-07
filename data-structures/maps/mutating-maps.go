package main

import (
	"errors"
	"fmt"
	"sort"
)

/**
 * deletableUser merepresentasikan akun pengguna yang memiliki status
 * apakah akun tersebut dijadwalkan untuk dihapus dari sistem.
 */
type deletableUser struct {
	name                 string
	number               int
	scheduledForDeletion bool
}

/**
 * deleteIfNecessary memeriksa apakah pengguna ada di dalam map dan dijadwalkan
 * untuk dihapus; jika ya, kunci tersebut dihapus dari map menggunakan delete().
 * Konsep Go: comma-ok idiom (penggunaTarget, tersedia := petaPengguna[namaPengguna]) dan mutasi map.
 */
func deleteIfNecessary(petaPengguna map[string]deletableUser, namaPengguna string) (berhasilDihapus bool, galatPenghapusan error) {
	// Menggunakan comma-ok idiom untuk memastikan kunci benar-benar ada di dalam map.
	penggunaTarget, tersedia := petaPengguna[namaPengguna]
	if !tersedia {
		return false, errors.New("not found")
	}

	// Jika pengguna tidak dijadwalkan untuk dihapus, pertahankan datanya di map.
	if !penggunaTarget.scheduledForDeletion {
		return false, nil
	}

	// Menghapus entri dari map secara langsung karena map bersifat reference type.
	delete(petaPengguna, namaPengguna)

	return true, nil
}

/**
 * testDeleteIfNecessary menjalankan pengujian penghapusan bersyarat terhadap
 * satu nama pengguna dan mencetak status hasil operasinya.
 */
func testDeleteIfNecessary(petaPengguna map[string]deletableUser, namaPengguna string) {
	fmt.Printf("Attempting to delete %s...\n", namaPengguna)
	defer fmt.Println("====================================")

	berhasilDihapus, galatPenghapusan := deleteIfNecessary(petaPengguna, namaPengguna)
	if galatPenghapusan != nil {
		fmt.Println(galatPenghapusan)

		return
	}

	if berhasilDihapus {
		fmt.Println("Deleted:", namaPengguna)

		return
	}

	fmt.Println("Did not delete:", namaPengguna)
}

/**
 * runMutatingMapsExercise menjalankan skenario mutasi dan penghapusan map,
 * lalu mencetak sisa kunci map dalam urutan alfabetis yang konsisten.
 */
func runMutatingMapsExercise() {
	petaPengguna := map[string]deletableUser{
		"john": {
			name:                 "john",
			number:               18965554631,
			scheduledForDeletion: true,
		},
		"elon": {
			name:                 "elon",
			number:               19875556452,
			scheduledForDeletion: true,
		},
		"breanna": {
			name:                 "breanna",
			number:               98575554231,
			scheduledForDeletion: false,
		},
		"kade": {
			name:                 "kade",
			number:               10765557221,
			scheduledForDeletion: false,
		},
	}

	testDeleteIfNecessary(petaPengguna, "john")
	testDeleteIfNecessary(petaPengguna, "musk")
	testDeleteIfNecessary(petaPengguna, "santa")
	testDeleteIfNecessary(petaPengguna, "kade")

	// Mengumpulkan dan mengurutkan kunci map karena iterasi map di Go tidak terurut.
	daftarKunci := []string{}

	for namaPengguna := range petaPengguna {
		daftarKunci = append(daftarKunci, namaPengguna)
	}

	sort.Strings(daftarKunci)

	fmt.Println("Final map keys:")

	for _, namaPengguna := range daftarKunci {
		fmt.Println(" - ", namaPengguna)
	}
}
