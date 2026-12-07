# Functions Advanced — Fungsi Tingkat Lanjut di Go

Ringkasan konsep fungsi tingkat lanjut di Go: *first-class* & *higher-order functions*, *function currying*, pernyataan `defer` (urutan LIFO dan *resource cleanup*), *closures* yang menangkap *state* luar, serta *anonymous functions*.

## 1. First-Class & Higher-Order Functions

Di Go, fungsi adalah ***first-class citizen*** (warga kelas satu). Artinya, fungsi dapat diperlakukan persis seperti tipe data lainnya (`int`, `string`, `struct`):
- Disimpan di dalam variabel.
- Dikirim sebagai **argumen** ke fungsi lain.
- Dikembalikan sebagai ***return value*** dari fungsi lain.

Fungsi yang menerima fungsi lain sebagai parameter dan/atau mengembalikan fungsi lain disebut ***higher-order function***.

Contoh pada `higher-order.go`, fungsi `getFormattedMessages` menerima parameter `formatter` bertipe `func(string) string`:

```go
func getFormattedMessages(messages []string, formatter func(string) string) []string {
	formattedMessages := []string{}

	for _, message := range messages {
		formattedMessages = append(formattedMessages, formatter(message))
	}

	return formattedMessages
}
```

Dengan pola ini, logika iterasi slice cukup ditulis sekali, sementara perilaku pemformatannya (`addSignature` atau `addGreeting`) bisa disuntikkan secara fleksibel (*dependency injection* sederhana).

## 2. Function Currying

***Currying*** adalah teknik mengubah fungsi yang membutuhkan beberapa konfigurasi/argumen menjadi fungsi yang menerima sebagian argumen terlebih dahulu, lalu mengembalikan fungsi baru yang sudah "mengingat" konfigurasi tersebut.

Contoh pada `currying.go`:

```go
func getLogger(formatter func(string, string) string) func(string, string) {
	return func(first, second string) {
		fmt.Println(formatter(first, second))
	}
}
```

Penggunaannya di `testCurrying`:
- `getLogger(colonDelimit)` menghasilkan logger khusus dengan pemisah `": "` (untuk log error database).
- `getLogger(commaDelimit)` menghasilkan logger khusus dengan pemisah `", "` (untuk log error mail server).

Manfaat currying di Go:
- Sangat populer pada **HTTP middleware** (membungkus `http.Handler` dengan logging, auth, atau rate-limiting).
- Menghindari pengulangan parameter konfigurasi yang sama di setiap pemanggilan.

## 3. Pernyataan `defer`

Kata kunci `defer` menunda eksekusi pemanggilan fungsi hingga **tepat sebelum fungsi pembungkusnya selesai (*return*)**, baik selesai secara normal maupun karena *early return* / `panic`.

### a. Menjamin Eksekusi di Semua Jalur `return` (`defer.go`)

Pada `logAndDelete` di `defer.go`, terdapat tiga titik `return` berbeda (`logNotFound`, `logAdmin`, `logDeleted`). Dengan menaruh `defer delete(users, name)` di baris paling atas, kita **tidak perlu** mengulang `delete(users, name)` sebelum setiap `return`:

```go
func logAndDelete(users map[string]user, name string) (logMessage string) {
	// Selalu dijalankan tepat sebelum logAndDelete keluar, di jalur return mana pun.
	defer delete(users, name)

	foundUser, exists := users[name]
	if !exists {
		return logNotFound
	}
	if foundUser.admin {
		return logAdmin
	}

	return logDeleted
}
```

### b. Urutan Eksekusi LIFO (*Last-In, First-Out*)

Jika terdapat beberapa pernyataan `defer` dalam satu fungsi, Go menaruhnya ke dalam tumpukan (*stack*). `defer` yang didaftarkan **terakhir** akan dieksekusi **pertama**.

```mermaid
flowchart TD
    Step1["1. defer fmt.Println('Pertama') -> masuk stack"] --> Step2["2. defer fmt.Println('Kedua') -> masuk stack"]
    Step2 --> Step3["3. Body fungsi selesai / return"]
    Step3 --> Pop2["4. Eksekusi: 'Kedua' (Last-In, First-Out)"]
    Pop2 --> Pop1["5. Eksekusi: 'Pertama'"]
```

### c. Kegunaan Utama: *Resource Cleanup*

`defer` adalah idiom wajib di Go untuk melepaskan resource agar tidak bocor (*resource leak*), karena pembukaan dan penutupan resource bisa ditulis bersebelahan:

```go
file, openError := os.Open("config.json")
if openError != nil {
	return openError
}
defer file.Close() // Dijamin tertutup saat fungsi berakhir
```

Pola yang sama dipakai untuk `databaseConnection.Close()`, `httpResponse.Body.Close()`, dan `mutex.Unlock()`.

### d. Gotcha Umum pada `defer`

1. **Argumen dievaluasi langsung saat `defer` dipanggil**, bukan saat fungsi tertunda dijalankan:
   ```go
   counter := 10
   defer fmt.Println(counter) // Mencetak 10, BUKAN 20!
   counter = 20
   ```
   *(Jika ingin membaca nilai terbaru saat keluar, bungkus di dalam closure: `defer func() { fmt.Println(counter) }()`.)*
2. **Jangan taruh `defer` di dalam loop besar**: `defer` baru berjalan saat **fungsi** selesai, bukan saat iterasi loop selesai. Membuka ribuan file dengan `defer file.Close()` di dalam `for` akan menahan semua file terbuka hingga fungsi berakhir. Ekstrak isi loop ke fungsi helper tersendiri.

## 4. Closures (Menangkap State Luar)

***Closure*** adalah fungsi yang mereferensikan variabel dari ruang lingkup (*scope*) di luar tubuhnya sendiri. Variabel yang ditangkap tersebut tetap hidup di memori selama fungsi closure-nya masih direferensikan, meskipun fungsi pembuatnya sudah selesai dijalankan.

Contoh pada `adder()` di `closures.go`:

```go
func adder() func(int) int {
	sum := 0

	return func(amount int) int {
		sum += amount
		return sum
	}
}
```

Di `testClosures`, pemanggilan `countAdder, costAdder := adder(), adder()` menciptakan **dua closure independen**:
- `countAdder` memiliki variabel `sum` sendiri untuk menghitung jumlah email.
- `costAdder` memiliki variabel `sum` sendiri untuk menjumlahkan biaya dalam satuan sen.

Perubahan pada `countAdder` sama sekali tidak memengaruhi `costAdder`, karena setiap pemanggilan `adder()` mengalokasikan state `sum` baru yang terisolasi.

## 5. Anonymous Functions

***Anonymous function*** (fungsi anonim) adalah fungsi yang didefinisikan **tanpa nama**, biasanya langsung di tempat ia dibutuhkan (misalnya sebagai argumen fungsi lain, nilai `defer`, atau goroutine).

Contoh pada `printReports` di `anonymous-functions.go`:

```go
for _, message := range messages {
	printCostReport(func(messageText string) int {
		return len(messageText) * 2
	}, message)
}
```

### Perbandingan Singkat

| Konsep | Definisi Inti | Contoh di Folder Ini |
| --- | --- | --- |
| **Higher-Order Function** | Fungsi yang menerima atau mengembalikan fungsi lain. | `getFormattedMessages` (`higher-order.go`) |
| **Currying** | Mengembalikan fungsi terspesialisasi dengan konfigurasi yang sudah terikat. | `getLogger` (`currying.go`) |
| **Closure** | Fungsi yang menangkap & mempertahankan variabel dari scope luar. | `adder` (`closures.go`) |
| **Anonymous Function** | Fungsi tanpa nama yang ditulis inline saat dibutuhkan. | Kalkulator biaya di `printReports` (`anonymous-functions.go`) |

> **Best Practice:** Gunakan *anonymous function* untuk logika singkat sekali pakai (1–5 baris). Jika logikanya panjang atau dipakai di beberapa tempat, beri nama sebagai fungsi biasa agar mudah dibaca dan diuji (*unit test*).

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan fungsi tingkat lanjut di `functions/advanced/`.
- `higher-order.go` — latihan *higher-order function* dengan parameter fungsi formatter (`getFormattedMessages`, `addSignature`, `addGreeting`, `runHigherOrderExercise`).
- `currying.go` — latihan *function currying* untuk membuat logger dengan pemisah berbeda (`getLogger`, `colonDelimit`, `commaDelimit`, `runCurryingExercise`).
- `defer.go` — latihan pernyataan `defer` untuk memastikan penghapusan user pada setiap jalur return (`logAndDelete`, `runDeferExercise`).
- `closures.go` — latihan *closure* untuk melacak jumlah email dan total biaya secara terisolasi (`adder`, `runClosuresExercise`).
- `anonymous-functions.go` — latihan *anonymous function* yang dikirim langsung sebagai argumen kalkulator biaya (`printReports`, `printCostReport`, `runAnonymousFunctionsExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./functions/advanced
```
