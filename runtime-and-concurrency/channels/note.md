# Runtime & Concurrency — Goroutines dan Channels

Ringkasan lengkap tentang model konkurensi Go: *goroutine* yang ringan, komunikasi aman antar-goroutine lewat *unbuffered* dan *buffered channel*, pencegahan *deadlock*, *directional channel*, penutupan channel (`close` & `range`), serta *multiplexing* dengan `select`, `default`, dan `time.NewTicker`.

> **Filosofi Konkurensi Go:** *"Do not communicate by sharing memory; instead, share memory by communicating."* — Alih-alih berbagi variabel lalu menguncinya secara manual di mana-mana, goroutine dapat saling bertukar data secara terkoordinasi melalui **channel**.

## 1. Goroutines (`go func()`)

**Goroutine** adalah unit eksekusi ringan (*lightweight thread*) yang dikelola langsung oleh **Go Runtime** (bukan langsung oleh OS). Cukup tambahkan kata kunci `go` sebelum pemanggilan fungsi untuk menjalankannya secara konkuren.

```go
func sendEmailAsync(message string) {
	go func() {
		time.Sleep(25 * time.Millisecond)
		fmt.Printf("Email received: '%s'\n", message)
	}()

	// Baris ini langsung dieksekusi tanpa menunggu goroutine di atas selesai.
	fmt.Printf("Email sent: '%s'\n", message)
}
```

Karakteristik penting goroutine:

- **Sangat hemat memori:** Stack awal goroutine hanya sekitar ~2 KB dan dapat tumbuh/menyusut secara dinamis, jauh lebih kecil dibanding OS thread (~1–2 MB). Program Go dapat menjalankan puluhan ribu goroutine secara bersamaan.
- **Non-blocking:** Pemanggilan `go someFunction()` langsung kembali ke pemanggil tanpa menunggu fungsi tersebut selesai.
- **Main goroutine adalah penentu hidup-mati program:** Jika fungsi `main()` selesai, seluruh goroutine lain langsung dihentikan secara paksa oleh runtime meskipun belum selesai bekerja. Karena itu kita memerlukan sinkronisasi (seperti **channel** atau `sync.WaitGroup`), bukan `time.Sleep` di kode produksi.

## 2. Unbuffered vs Buffered Channels

**Channel** adalah pipa bertipe (*typed conduit*) tempat goroutine mengirim (`channel <- value`) dan menerima (`value := <-channel`) data secara aman. Channel selalu dibuat menggunakan `make`.

| Aspek | Unbuffered Channel | Buffered Channel |
| --- | --- | --- |
| **Cara Membuat** | `make(chan string)` | `make(chan string, 3)` |
| **Kapasitas Buffer** | `0` (tidak menyimpan antrean) | `N` (menyimpan hingga `N` elemen) |
| **Perilaku Kirim (`<-`)** | **Memblokir** sampai ada goroutine lain yang siap menerima secara bersamaan (*synchronous handoff*). | Hanya memblokir jika buffer **penuh** (`len == cap`). |
| **Perilaku Terima (`<-`)** | **Memblokir** sampai ada goroutine lain yang mengirim nilai. | Hanya memblokir jika buffer **kosong** (`len == 0`). |
| **Kapan Dipakai** | Sinkronisasi ketat antar-goroutine (memastikan penerima benar-benar sudah menerima sinyal). | Antrean pekerjaan (*queue*), meredam lonjakan produser (*burst*), atau membatasi konkurensi (*semaphore*). |

### Pola Sinyal Tanpa Data: `chan struct{}`

Jika channel hanya dipakai untuk mengirim **sinyal/notifikasi** (seperti pada `channels-send.go` dan `channels-practice.go`), gunakan `chan struct{}` karena `struct{}{}` memakan **0 byte** memori:

```go
databaseChannel := make(chan struct{})

go func() {
	databaseChannel <- struct{}{}
}()

<-databaseChannel // Menunggu sinyal tanpa peduli nilainya
```

## 3. Channel Blocking & Penyebab Deadlock

**Deadlock** terjadi ketika seluruh goroutine dalam program berada dalam status *blocked* menunggu sesuatu yang tidak akan pernah terjadi. Go runtime akan mendeteksi kondisi ini dan menghentikan program dengan:

```text
fatal error: all goroutines are asleep - deadlock!
```

### Penyebab Deadlock yang Paling Sering Terjadi

1. **Mengirim ke unbuffered channel di goroutine yang sama sebelum ada pembaca:**
   ```go
   // DEADLOCK! Tidak ada goroutine lain yang membaca dari channel.
   isOldChannel := make(chan bool)
   isOldChannel <- true
   result := <-isOldChannel
   ```
   **Solusi:** Jalankan pengirim di goroutine terpisah (seperti `filterOldEmails` di `channels-deadlock.go`), atau gunakan *buffered channel* jika jumlah item sudah diketahui pasti (seperti `addEmailsToQueue` di `buffered-channels.go`).
2. **Membaca lebih banyak data daripada yang dikirim** tanpa menutup channel.
3. **Menggunakan `for value := range channel` pada channel yang tidak pernah di-`close()`** oleh pengirim.
4. **Operasi pada `nil` channel:** Mengirim ke atau menerima dari channel bernilai `nil` (`var nilChannel chan int`) akan memblokir selamanya.

```mermaid
flowchart LR
    Pinger["Goroutine Pinger (runPinger)"] -->|"pingChannel <- struct{}{}"| Ponger["Goroutine Ponger (runPonger)"]
    Ponger -->|"pongChannel <- struct{}{}"| Pinger
    Pinger -.->|"close(pingChannel)"| Ponger
    Ponger -.->|"close(pongChannel)"| Pinger
```

## 4. Directional Channels (`chan<-` dan `<-chan`)

Pada parameter fungsi, kita dapat membatasi arah channel agar compiler menjamin fungsi tersebut **hanya mengirim** atau **hanya menerima**. Channel dua arah (`chan T`) otomatis dapat dikonversi menjadi channel satu arah saat dikirim ke fungsi.

| Tipe | Arah | Operasi yang Diizinkan | Contoh Penggunaan |
| --- | --- | --- | --- |
| `chan T` | Dua arah (*bidirectional*) | Kirim, terima, `close()` | Inisialisasi dengan `make(chan T)` |
| `chan<- T` | *Send-only* (hanya kirim) | `channel <- value`, `close(channel)` | Fungsi produser / pengirim tugas |
| `<-chan T` | *Receive-only* (hanya terima) | `value := <-channel`, `for range` | Fungsi konsumer, `time.Ticker.C`, `time.After(...)` |

Contoh nyata dari `select-default.go`:

```go
// Kedua parameter hanya boleh dibaca (receive-only), tidak bisa dikirimi data atau di-close.
func saveBackups(snapshotTicker, saveAfter <-chan time.Time) {
	// ...
}
```

## 5. Menutup Channel (`close`) dan Iterasi `for range`

Pengirim dapat memanggil `close(channel)` untuk memberi tahu penerima bahwa **tidak akan ada lagi data yang dikirim**.

### Cara Membaca Hingga Channel Ditutup

1. **Comma-ok idiom** (seperti di `close-channel.go` dan `select-channel.go`):
   ```go
   for {
   	sentCount, isOpen := <-sentCountChannel
   	if !isOpen {
   		break
   	}
   	totalReports += sentCount
   }
   ```
2. **Loop `for value := range channel`** (lebih ringkas, seperti di `range-channel.go`):
   ```go
   // Otomatis berhenti saat fibonacciChannel ditutup dan seluruh data tersisa sudah dibaca.
   for fibonacciValue := range fibonacciChannel {
   	fmt.Println(fibonacciValue)
   }
   ```

### Aturan & Gotcha Penting `close()`

- **Selalu tutup channel dari sisi pengirim, BUKAN penerima.**
- **Panic jika mengirim ke channel yang sudah ditutup** (`send on closed channel`).
- **Panic jika menutup channel dua kali** (`close of closed channel`).
- **Membaca dari channel yang sudah ditutup TIDAK panic** — ia langsung mengembalikan *zero value* dari tipe channel tersebut dengan status `isOpen == false`.
- Channel tidak wajib ditutup jika tidak ada penerima yang menunggu sinyal penutupan (seperti `for range`); *garbage collector* tetap akan membersihkan channel yang sudah tidak direferensikan.

## 6. Multiplexing dengan `select`

Statement `select` memungkinkan satu goroutine menunggu operasi pada **beberapa channel secara bersamaan** (mirip `switch`, tetapi setiap `case` adalah operasi komunikasi channel).

```go
func logMessages(emailChannel, smsChannel chan string) {
	for {
		select {
		case emailMessage, isOpen := <-emailChannel:
			if !isOpen {
				return
			}
			logEmailMessage(emailMessage)
		case smsMessage, isOpen := <-smsChannel:
			if !isOpen {
				return
			}
			logSmsMessage(smsMessage)
		}
	}
}
```

Perilaku `select`:
- Jika **satu** `case` siap, `case` tersebut langsung dijalankan.
- Jika **lebih dari satu** `case` siap secara bersamaan, Go memilih salah satunya secara **acak (*pseudo-random*)** agar tidak terjadi kelaparan (*starvation*) pada channel tertentu.
- Jika **tidak ada** `case` yang siap dan tidak ada `default`, `select` akan memblokir hingga salah satu channel siap.

## 7. Non-Blocking `default`, `time.NewTicker`, dan `time.After`

Menambahkan blok `default` di dalam `select` membuat pengecekan channel bersifat **non-blocking**: jika tidak ada channel yang siap saat itu juga, cabang `default` langsung dieksekusi.

```go
func saveBackups(snapshotTicker, saveAfter <-chan time.Time) {
	for {
		select {
		case <-snapshotTicker:
			takeSnapshot()
		case <-saveAfter:
			saveSnapshot()
			return
		default:
			waitForData()
			time.Sleep(50 * time.Millisecond)
		}
	}
}
```

### Timer & Ticker di Package `time`

- **`time.NewTicker(duration)`**: Mengirim sinyal waktu berulang setiap interval `duration` lewat channel `ticker.C` (`<-chan time.Time`). **Wajib** memanggil `defer ticker.Stop()` agar tidak terjadi kebocoran resource (*goroutine/timer leak*).
- **`time.After(duration)`**: Mengembalikan `<-chan time.Time` yang mengirim satu sinyal setelah `duration` berlalu — sangat praktis untuk *timeout* pada `select`.
- **Gotcha `default` dalam `for { select { ... } }`:** Tanpa jeda singkat (`time.Sleep`) atau pekerjaan nyata di dalam `default`, loop akan berputar sangat cepat (*busy-waiting*) dan menghabiskan 100% CPU.

## Daftar Latihan di Folder Ini

- `main.go` — *entrypoint* tunggal untuk menjalankan seluruh 9 latihan pada modul `channels`.
- `channels-intro.go` — pengenalan goroutine asinkron (`sendEmailAsync`, `runChannelsIntroExercise`).
- `channels-deadlock.go` — pola pengirim-penerima pada *unbuffered channel* untuk menghindari deadlock (`filterOldEmails`, `runChannelsDeadlockExercise`).
- `channels-send.go` — sinkronisasi kesiapan database menggunakan token kosong `chan struct{}` (`waitForDatabases`, `getDatabasesChannel`, `runChannelsSendExercise`).
- `buffered-channels.go` — antrean pengiriman email memakai *buffered channel* (`addEmailsToQueue`, `sendQueuedEmails`, `runBufferedChannelsExercise`).
- `close-channel.go` — menutup channel dari sisi pengirim dan mendeteksinya via *comma-ok idiom* (`sendReports`, `countReports`, `runCloseChannelExercise`).
- `range-channel.go` — iterasi deret Fibonacci secara konkuren memakai `for-range` pada channel (`generateFibonacci`, `concurrentFibonacci`, `runRangeChannelExercise`).
- `select-channel.go` — *multiplexing* dua channel pesan (email dan SMS) dengan `select` (`logMessages`, `sendToLogger`, `runSelectChannelExercise`).
- `select-default.go` — *non-blocking* `select` dengan cabang `default`, `time.NewTicker`, dan `time.After` (`saveBackups`, `testSaveBackups`, `runSelectDefaultExercise`).
- `channels-practice.go` — praktik koordinasi dua arah (ping-pong) antar-goroutine menggunakan dua unbuffered channel (`playPingPong`, `runPinger`, `runPonger`, `runChannelsPracticeExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./runtime-and-concurrency/channels
```
