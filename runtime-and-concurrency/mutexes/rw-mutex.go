package main

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

/**
 * readWriteCounter menyimpan jumlah kemunculan per kunci secara aman menggunakan sync.RWMutex.
 * RWMutex memungkinkan banyak goroutine membaca secara bersamaan (RLock) selama tidak ada
 * goroutine yang sedang melakukan penulisan eksklusif (Lock).
 */
type readWriteCounter struct {
	counts map[string]int
	mutex  *sync.RWMutex
}

/**
 * increment menambah nilai penghitung untuk kunci tertentu dengan kunci tulis eksklusif.
 * Hanya satu penulis yang diizinkan masuk dan seluruh pembaca akan menunggu hingga Unlock dipanggil.
 */
func (penghitung readWriteCounter) increment(kunci string) {
	// Lock mengambil kunci tulis eksklusif pada RWMutex.
	penghitung.mutex.Lock()
	defer penghitung.mutex.Unlock()

	penghitung.slowIncrement(kunci)
}

/**
 * value membaca nilai penghitung untuk kunci tertentu menggunakan kunci baca (RLock).
 * Beberapa pembaca dapat memanggil metode ini secara paralel tanpa saling memblokir.
 */
func (penghitung readWriteCounter) value(kunci string) int {
	// RLock mengambil kunci baca bersama yang memperbolehkan pembaca lain masuk secara simultan.
	penghitung.mutex.RLock()
	defer penghitung.mutex.RUnlock()

	return penghitung.counts[kunci]
}

/**
 * slowIncrement mensimulasikan pembaruan map yang memerlukan waktu untuk memverifikasi
 * bahwa proteksi kunci tulis RWMutex mencegah data race.
 */
func (penghitung readWriteCounter) slowIncrement(kunci string) {
	jumlahSaatIni := penghitung.counts[kunci]
	time.Sleep(time.Microsecond)
	jumlahSaatIni++
	penghitung.counts[kunci] = jumlahSaatIni
}

/**
 * readWriteEmailCase menyimpan pasangan alamat email dan jumlah penambahan
 * untuk skenario pengujian readWriteCounter.
 */
type readWriteEmailCase struct {
	email string
	count int
}

/**
 * testReadWriteCounter menjalankan penambahan konkuren lalu membaca seluruh nilai
 * di bawah perlindungan RLock untuk mendemonstrasikan pembacaan bersamaan pada RWMutex.
 */
func testReadWriteCounter(penghitung readWriteCounter, daftarKasusEmail []readWriteEmailCase) {
	emailUnik := make(map[string]struct{})
	var grupTunggu sync.WaitGroup

	for _, kasusEmail := range daftarKasusEmail {
		emailUnik[kasusEmail.email] = struct{}{}

		for indeks := 0; indeks < kasusEmail.count; indeks++ {
			grupTunggu.Add(1)

			go func(kasusSaatIni readWriteEmailCase) {
				penghitung.increment(kasusSaatIni.email)
				grupTunggu.Done()
			}(kasusEmail)
		}
	}

	grupTunggu.Wait()

	daftarEmailTerurut := make([]string, 0, len(emailUnik))

	for alamatEmail := range emailUnik {
		daftarEmailTerurut = append(daftarEmailTerurut, alamatEmail)
	}

	sort.Strings(daftarEmailTerurut)

	// Mengambil RLock luar sambil tetap memanggil value() yang juga memakai RLock (aman pada RWMutex).
	penghitung.mutex.RLock()
	defer penghitung.mutex.RUnlock()

	for _, alamatEmail := range daftarEmailTerurut {
		fmt.Printf("Email: %s has %d emails\n", alamatEmail, penghitung.value(alamatEmail))
	}

	fmt.Println("=====================================")
}

/**
 * runReadWriteMutexExercise menjalankan rangkaian pengujian readWriteCounter
 * untuk memperlihatkan penggunaan sync.RWMutex pada skenario banyak pembaca dan penulis.
 */
func runReadWriteMutexExercise() {
	penghitung := readWriteCounter{
		counts: make(map[string]int),
		mutex:  &sync.RWMutex{},
	}

	testReadWriteCounter(penghitung, []readWriteEmailCase{
		{
			email: "john@example.com",
			count: 23,
		},
		{
			email: "john@example.com",
			count: 29,
		},
		{
			email: "jill@example.com",
			count: 31,
		},
		{
			email: "jill@example.com",
			count: 67,
		},
	})

	testReadWriteCounter(penghitung, []readWriteEmailCase{
		{
			email: "kaden@example.com",
			count: 23,
		},
		{
			email: "george@example.com",
			count: 126,
		},
		{
			email: "kaden@example.com",
			count: 31,
		},
		{
			email: "george@example.com",
			count: 453,
		},
	})
}
