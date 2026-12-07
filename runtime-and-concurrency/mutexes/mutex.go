package main

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

/**
 * mutexCounter menyimpan jumlah kemunculan per kunci secara aman terhadap race condition
 * menggunakan sync.Mutex untuk mengunci akses baca maupun tulis secara eksklusif.
 */
type mutexCounter struct {
	counts map[string]int
	mutex  *sync.Mutex
}

/**
 * increment menambah nilai penghitung untuk kunci tertentu secara thread-safe.
 * Mengunci mutex sebelum memodifikasi map dan melepaskannya lewat defer agar aman dari deadlock.
 */
func (penghitung mutexCounter) increment(kunci string) {
	// Mengunci akses eksklusif agar hanya satu goroutine yang dapat menulis pada satu waktu.
	penghitung.mutex.Lock()
	defer penghitung.mutex.Unlock()

	penghitung.slowIncrement(kunci)
}

/**
 * value membaca nilai penghitung untuk kunci tertentu secara thread-safe.
 * Menggunakan Lock dan Unlock penuh karena sync.Mutex tidak membedakan kunci baca dan tulis.
 */
func (penghitung mutexCounter) value(kunci string) int {
	penghitung.mutex.Lock()
	defer penghitung.mutex.Unlock()

	return penghitung.counts[kunci]
}

/**
 * slowIncrement mensimulasikan operasi pembaruan data yang lambat agar potensi
 * race condition mudah terlihat jika tidak dilindungi oleh mutex.
 */
func (penghitung mutexCounter) slowIncrement(kunci string) {
	jumlahSaatIni := penghitung.counts[kunci]
	// Jeda singkat mensimulasikan proses baca-ubah-tulis yang rentan terhadap data race.
	time.Sleep(time.Microsecond)
	jumlahSaatIni++
	penghitung.counts[kunci] = jumlahSaatIni
}

/**
 * emailCountCase merepresentasikan skenario pengujian jumlah email yang akan
 * ditambahkan secara konkuren untuk satu alamat email.
 */
type emailCountCase struct {
	email string
	count int
}

/**
 * testMutexCounter menjalankan banyak goroutine secara bersamaan untuk menambah
 * penghitung email lalu mencetak hasil akhir yang terurut berdasarkan alamat email.
 */
func testMutexCounter(penghitung mutexCounter, daftarKasusEmail []emailCountCase) {
	emailUnik := make(map[string]struct{})
	var grupTunggu sync.WaitGroup

	for _, kasusEmail := range daftarKasusEmail {
		emailUnik[kasusEmail.email] = struct{}{}

		for indeks := 0; indeks < kasusEmail.count; indeks++ {
			grupTunggu.Add(1)

			// Meluncurkan goroutine baru untuk setiap penambahan guna menguji keamanan konkuren.
			go func(kasusSaatIni emailCountCase) {
				penghitung.increment(kasusSaatIni.email)
				grupTunggu.Done()
			}(kasusEmail)
		}
	}

	// Menunggu seluruh goroutine selesai sebelum membaca hasil akhir.
	grupTunggu.Wait()

	daftarEmailTerurut := make([]string, 0, len(emailUnik))

	for alamatEmail := range emailUnik {
		daftarEmailTerurut = append(daftarEmailTerurut, alamatEmail)
	}

	sort.Strings(daftarEmailTerurut)

	for _, alamatEmail := range daftarEmailTerurut {
		fmt.Printf("Email: %s has %d emails\n", alamatEmail, penghitung.value(alamatEmail))
	}

	fmt.Println("=====================================")
}

/**
 * runMutexExercise menjalankan rangkaian pengujian mutexCounter untuk
 * memperlihatkan bagaimana sync.Mutex mencegah race condition pada map.
 */
func runMutexExercise() {
	penghitung := mutexCounter{
		counts: make(map[string]int),
		mutex:  &sync.Mutex{},
	}

	testMutexCounter(penghitung, []emailCountCase{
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

	testMutexCounter(penghitung, []emailCountCase{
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
