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
 * Konsep Go: comma-ok idiom (targetUser, exists := users[name]) dan mutasi map.
 */
func deleteIfNecessary(users map[string]deletableUser, name string) (deleted bool, deleteError error) {
	// Menggunakan comma-ok idiom untuk memastikan kunci benar-benar ada di dalam map.
	targetUser, exists := users[name]
	if !exists {
		return false, errors.New("not found")
	}

	// Jika pengguna tidak dijadwalkan untuk dihapus, pertahankan datanya di map.
	if !targetUser.scheduledForDeletion {
		return false, nil
	}

	// Menghapus entri dari map secara langsung karena map bersifat reference type.
	delete(users, name)

	return true, nil
}

/**
 * testDeleteIfNecessary menjalankan pengujian penghapusan bersyarat terhadap
 * satu nama pengguna dan mencetak status hasil operasinya.
 */
func testDeleteIfNecessary(users map[string]deletableUser, name string) {
	fmt.Printf("Attempting to delete %s...\n", name)
	defer fmt.Println("====================================")

	deleted, deleteError := deleteIfNecessary(users, name)
	if deleteError != nil {
		fmt.Println(deleteError)

		return
	}

	if deleted {
		fmt.Println("Deleted:", name)

		return
	}

	fmt.Println("Did not delete:", name)
}

/**
 * runMutatingMapsExercise menjalankan skenario mutasi dan penghapusan map,
 * lalu mencetak sisa kunci map dalam urutan alfabetis yang konsisten.
 */
func runMutatingMapsExercise() {
	users := map[string]deletableUser{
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

	testDeleteIfNecessary(users, "john")
	testDeleteIfNecessary(users, "musk")
	testDeleteIfNecessary(users, "santa")
	testDeleteIfNecessary(users, "kade")

	// Mengumpulkan dan mengurutkan kunci map karena iterasi map di Go tidak terurut.
	keys := []string{}

	for name := range users {
		keys = append(keys, name)
	}

	sort.Strings(keys)

	fmt.Println("Final map keys:")

	for _, name := range keys {
		fmt.Println(" - ", name)
	}
}
