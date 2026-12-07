# Runtime & Concurrency — Mutexes & Sinkronisasi State Bersama

Ringkasan lengkap mengenai *data race* pada state bersama (khususnya `map`), sinkronisasi menggunakan `sync.Mutex` dan `sync.RWMutex`, koordinasi goroutine dengan `sync.WaitGroup`, serta cara mendeteksi *race condition* menggunakan *race detector* bawaan Go (`-race`).

## 1. Mengapa Data Race Terjadi?

**Data race** terjadi ketika dua atau lebih goroutine mengakses lokasi memori yang sama secara bersamaan, minimal satu di antaranya melakukan operasi tulis (*write*), dan tidak ada sinkronisasi di antara keduanya.

Perhatikan pola *read-modify-write* seperti pada `slowIncrement` di `mutex.go`:

```go
currentCount := counter.counts[key]
time.Sleep(time.Microsecond)
currentCount++
counter.counts[key] = currentCount
```

Jika Goroutine A dan Goroutine B membaca `currentCount == 10` pada saat yang sama, keduanya akan menghitung `11` dan menulis `11` — satu penambahan hilang (*lost update*).

> **Gotcha Penting `map` di Go:** Tipe bawaan `map` di Go **tidak aman untuk akses tulis konkuren** (*not thread-safe*). Jika dua goroutine menulis ke `map` (atau satu menulis sementara yang lain membaca) secara bersamaan tanpa kunci, Go runtime akan langsung menghentikan program dengan **`fatal error: concurrent map writes`** atau **`concurrent map read and map write`**. Fatal error ini **tidak bisa ditangkap dengan `recover()`**.

## 2. `sync.Mutex` (Mutual Exclusion)

`sync.Mutex` menyediakan kunci eksklusif (*mutual exclusion*): hanya **satu goroutine** pada satu waktu yang boleh memasuki *critical section* antara `Lock()` dan `Unlock()`. Goroutine lain yang memanggil `Lock()` akan menunggu (*blocked*) sampai kunci dilepaskan.

```go
type mutexCounter struct {
	counts map[string]int
	mutex  *sync.Mutex
}

func (counter mutexCounter) increment(key string) {
	counter.mutex.Lock()
	defer counter.mutex.Unlock()

	counter.slowIncrement(key)
}

func (counter mutexCounter) value(key string) int {
	counter.mutex.Lock()
	defer counter.mutex.Unlock()

	return counter.counts[key]
}
```

### Best Practices & Gotcha `sync.Mutex`

1. **Selalu pasangkan `Lock()` dengan `defer ...Unlock()`:** Dengan `defer`, kunci dijamin selalu dilepaskan meskipun fungsi melakukan *early return* atau terjadi `panic`, sehingga mencegah *deadlock*.
2. **Jangan pernah menyalin (`copy`) `sync.Mutex` secara *by value*:** Jika struct yang berisi `sync.Mutex` (bukan pointer) dikirim *by value* ke fungsi atau memakai *value receiver*, setiap salinan akan memiliki kunci yang berbeda sehingga proteksi gagal total (dan `go vet` akan memunculkan peringatan *copylocks*). Solusinya: simpan sebagai pointer `*sync.Mutex` (seperti pada `mutexCounter`) **atau** selalu gunakan *pointer receiver* (`func (counter *mutexCounter) ...`).
3. **Tidak *re-entrant*:** Memanggil `Lock()` dua kali pada `sync.Mutex` yang sama di dalam goroutine yang sama sebelum `Unlock()` akan langsung menyebabkan **deadlock**.
4. **Kunci juga operasi baca (`value`):** Meskipun operasi baca tidak mengubah data, ia tetap wajib dilindungi kunci agar tidak berbenturan dengan goroutine yang sedang menulis ke `map`.

## 3. `sync.RWMutex` (Read-Write Mutex)

Pada `sync.Mutex`, dua goroutine yang sama-sama hanya ingin **membaca** data tetap harus saling mengantre. Jika beban kerja aplikasi didominasi operasi baca (*read-heavy*), hal ini bisa menjadi *bottleneck*.

`sync.RWMutex` memisahkan kunci menjadi dua jenis:

- **Read Lock (`RLock()` / `RUnlock()`):** Bisa dipegang oleh **banyak goroutine pembaca secara bersamaan** selama tidak ada penulis yang memegang kunci tulis.
- **Write Lock (`Lock()` / `Unlock()`):** Bersifat **eksklusif penuh** — menunggu semua pembaca selesai, lalu memblokir seluruh pembaca dan penulis lain hingga `Unlock()` dipanggil.

```go
type readWriteCounter struct {
	counts map[string]int
	mutex  *sync.RWMutex
}

func (counter readWriteCounter) increment(key string) {
	counter.mutex.Lock()
	defer counter.mutex.Unlock()

	counter.slowIncrement(key)
}

func (counter readWriteCounter) value(key string) int {
	counter.mutex.RLock()
	defer counter.mutex.RUnlock()

	return counter.counts[key]
}
```

### Alur Akses `sync.RWMutex`

```mermaid
flowchart TD
    Request["Goroutine Mengakses State"] --> Type{"Jenis Operasi?"}
    Type -->|"Baca (RLock)"| CheckWriter{"Ada Penulis Aktif / Menunggu?"}
    CheckWriter -->|"Tidak"| ReadParallel["Masuk Bersamaan dengan Pembaca Lain"]
    CheckWriter -->|"Ya"| WaitRead["Tunggu Penulis Unlock()"]
    Type -->|"Tulis (Lock)"| WaitAll["Tunggu Semua Pembaca & Penulis Selesai"]
    WaitAll --> WriteExclusive["Masuk Sendirian (Eksklusif)"]
```

### Perbandingan `sync.Mutex` vs `sync.RWMutex`

| Aspek | `sync.Mutex` | `sync.RWMutex` |
| --- | --- | --- |
| **Metode Kunci** | `Lock()`, `Unlock()` | `Lock()`, `Unlock()`, `RLock()`, `RUnlock()` |
| **Pembacaan Paralel** | Tidak (1 goroutine per waktu) | **Ya** (banyak pembaca simultan) |
| **Penulisan** | Eksklusif (1 penulis) | Eksklusif (1 penulis, memblokir semua pembaca) |
| **Overhead Internal** | Lebih ringan dan sederhana | Sedikit lebih tinggi karena melacak jumlah pembaca |
| **Kapan Dipakai** | Default pilihan utama; baca & tulis seimbang atau *critical section* sangat singkat. | Beban kerja *read-heavy* (sangat sering dibaca, jarang diubah) seperti *in-memory cache* atau konfigurasi. |

> **Gotcha `RWMutex`:** Jangan pernah memanggil `Lock()` saat goroutine yang sama masih memegang `RLock()` (*lock upgrade* tidak didukung dan akan memicu **deadlock**). Selain itu, hindari *recursive `RLock()`* jika ada penulis yang menunggu, karena di Go penulis baru akan memblokir `RLock()` baru untuk mencegah *writer starvation* (sehingga panggilan `RLock()` bersarang bisa deadlock saat ada penulis konkuren).

## 4. Koordinasi Goroutine dengan `sync.WaitGroup`

Pada `mutex.go` dan `rw-mutex.go`, ratusan goroutine diluncurkan di dalam loop. `sync.WaitGroup` dipakai agar goroutine utama menunggu seluruh goroutine pekerja selesai sebelum mencetak hasil akhir:

```go
var waitGroup sync.WaitGroup

for index := 0; index < emailCase.count; index++ {
	// Wajib panggil Add SEBELUM meluncurkan goroutine.
	waitGroup.Add(1)

	go func(currentCase emailCountCase) {
		defer waitGroup.Done()
		counter.increment(currentCase.email)
	}(emailCase)
}

// Memblokir hingga seluruh goroutine memanggil Done().
waitGroup.Wait()
```

Aturan penting `sync.WaitGroup`:
- Panggil `waitGroup.Add(1)` **di luar** (sebelum) statement `go func()` agar tidak terjadi *race* antara `Add` dan `Wait`.
- Gunakan `defer waitGroup.Done()` di awal body goroutine agar counter selalu berkurang meskipun terjadi error atau early return.
- Jika `WaitGroup` dikirim ke fungsi lain, wajib dikirim sebagai **pointer** (`*sync.WaitGroup`), bukan *by value*.

## 5. Mendeteksi Race Condition dengan `-race`

Go menyediakan **Race Detector** bawaan yang sangat akurat untuk menemukan *data race* saat runtime. Jalankan pengujian atau program Anda dengan flag `-race`:

```bash
go test -race ./...
go run -race ./runtime-and-concurrency/mutexes
```

Jika ada akses memori konkuren yang tidak terlindungi, Go akan mencetak laporan lengkap beserta *stack trace* goroutine mana yang menulis dan mana yang membaca secara bersamaan (`WARNING: DATA RACE`).

> **Tip:** Biasakan selalu menyertakan `go test -race ./...` di pipeline CI Anda. Flag `-race` menambah overhead memori dan CPU, sehingga digunakan saat pengembangan dan pengujian, bukan pada binary produksi.

## Daftar Latihan di Folder Ini

- `main.go` — *entrypoint* tunggal untuk menjalankan latihan `sync.Mutex` dan `sync.RWMutex`.
- `mutex.go` — implementasi penghitung email *thread-safe* memakai `sync.Mutex` dan `sync.WaitGroup` (`mutexCounter`, `increment`, `value`, `slowIncrement`, `testMutexCounter`, `runMutexExercise`).
- `rw-mutex.go` — implementasi penghitung email *thread-safe* memakai `sync.RWMutex` dengan kunci baca paralel `RLock()`/`RUnlock()` dan kunci tulis `Lock()`/`Unlock()` (`readWriteCounter`, `testReadWriteCounter`, `runReadWriteMutexExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./runtime-and-concurrency/mutexes
```
