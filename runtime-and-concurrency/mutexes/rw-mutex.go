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
func (counter readWriteCounter) increment(key string) {
	// Lock mengambil kunci tulis eksklusif pada RWMutex.
	counter.mutex.Lock()
	defer counter.mutex.Unlock()

	counter.slowIncrement(key)
}

/**
 * value membaca nilai penghitung untuk kunci tertentu menggunakan kunci baca (RLock).
 * Beberapa pembaca dapat memanggil metode ini secara paralel tanpa saling memblokir.
 */
func (counter readWriteCounter) value(key string) int {
	// RLock mengambil kunci baca bersama yang memperbolehkan pembaca lain masuk secara simultan.
	counter.mutex.RLock()
	defer counter.mutex.RUnlock()

	return counter.counts[key]
}

/**
 * slowIncrement mensimulasikan pembaruan map yang memerlukan waktu untuk memverifikasi
 * bahwa proteksi kunci tulis RWMutex mencegah data race.
 */
func (counter readWriteCounter) slowIncrement(key string) {
	currentCount := counter.counts[key]
	time.Sleep(time.Microsecond)
	currentCount++
	counter.counts[key] = currentCount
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
func testReadWriteCounter(counter readWriteCounter, emailCases []readWriteEmailCase) {
	uniqueEmails := make(map[string]struct{})
	var waitGroup sync.WaitGroup

	for _, emailCase := range emailCases {
		uniqueEmails[emailCase.email] = struct{}{}

		for index := 0; index < emailCase.count; index++ {
			waitGroup.Add(1)

			go func(currentCase readWriteEmailCase) {
				counter.increment(currentCase.email)
				waitGroup.Done()
			}(emailCase)
		}
	}

	waitGroup.Wait()

	sortedEmails := make([]string, 0, len(uniqueEmails))

	for email := range uniqueEmails {
		sortedEmails = append(sortedEmails, email)
	}

	sort.Strings(sortedEmails)

	// Mengambil RLock luar sambil tetap memanggil value() yang juga memakai RLock (aman pada RWMutex).
	counter.mutex.RLock()
	defer counter.mutex.RUnlock()

	for _, email := range sortedEmails {
		fmt.Printf("Email: %s has %d emails\n", email, counter.value(email))
	}

	fmt.Println("=====================================")
}

/**
 * runReadWriteMutexExercise menjalankan rangkaian pengujian readWriteCounter
 * untuk memperlihatkan penggunaan sync.RWMutex pada skenario banyak pembaca dan penulis.
 */
func runReadWriteMutexExercise() {
	counter := readWriteCounter{
		counts: make(map[string]int),
		mutex:  &sync.RWMutex{},
	}

	testReadWriteCounter(counter, []readWriteEmailCase{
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

	testReadWriteCounter(counter, []readWriteEmailCase{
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
