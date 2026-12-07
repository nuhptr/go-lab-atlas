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
func (counter mutexCounter) increment(key string) {
	// Mengunci akses eksklusif agar hanya satu goroutine yang dapat menulis pada satu waktu.
	counter.mutex.Lock()
	defer counter.mutex.Unlock()

	counter.slowIncrement(key)
}

/**
 * value membaca nilai penghitung untuk kunci tertentu secara thread-safe.
 * Menggunakan Lock dan Unlock penuh karena sync.Mutex tidak membedakan kunci baca dan tulis.
 */
func (counter mutexCounter) value(key string) int {
	counter.mutex.Lock()
	defer counter.mutex.Unlock()

	return counter.counts[key]
}

/**
 * slowIncrement mensimulasikan operasi pembaruan data yang lambat agar potensi
 * race condition mudah terlihat jika tidak dilindungi oleh mutex.
 */
func (counter mutexCounter) slowIncrement(key string) {
	currentCount := counter.counts[key]
	// Jeda singkat mensimulasikan proses baca-ubah-tulis yang rentan terhadap data race.
	time.Sleep(time.Microsecond)
	currentCount++
	counter.counts[key] = currentCount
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
func testMutexCounter(counter mutexCounter, emailCases []emailCountCase) {
	uniqueEmails := make(map[string]struct{})
	var waitGroup sync.WaitGroup

	for _, emailCase := range emailCases {
		uniqueEmails[emailCase.email] = struct{}{}

		for index := 0; index < emailCase.count; index++ {
			waitGroup.Add(1)

			// Meluncurkan goroutine baru untuk setiap penambahan guna menguji keamanan konkuren.
			go func(currentCase emailCountCase) {
				counter.increment(currentCase.email)
				waitGroup.Done()
			}(emailCase)
		}
	}

	// Menunggu seluruh goroutine selesai sebelum membaca hasil akhir.
	waitGroup.Wait()

	sortedEmails := make([]string, 0, len(uniqueEmails))

	for email := range uniqueEmails {
		sortedEmails = append(sortedEmails, email)
	}

	sort.Strings(sortedEmails)

	for _, email := range sortedEmails {
		fmt.Printf("Email: %s has %d emails\n", email, counter.value(email))
	}

	fmt.Println("=====================================")
}

/**
 * runMutexExercise menjalankan rangkaian pengujian mutexCounter untuk
 * memperlihatkan bagaimana sync.Mutex mencegah race condition pada map.
 */
func runMutexExercise() {
	counter := mutexCounter{
		counts: make(map[string]int),
		mutex:  &sync.Mutex{},
	}

	testMutexCounter(counter, []emailCountCase{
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

	testMutexCounter(counter, []emailCountCase{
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
