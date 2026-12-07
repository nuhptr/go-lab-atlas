# Control Flow — Percabangan dan Perulangan di Go

Ringkasan lengkap mengenai alur kontrol (*control flow*) di Go: percabangan `if/else`, *tagless* `switch`, berbagai variasi perulangan `for` (karena Go hanya memiliki satu kata kunci loop), urutan evaluasi kondisi modulo pada FizzBuzz, serta penggunaan `continue` dan `break` beserta jebakan umum (*gotcha*) yang sering ditemui.

## 1. Percabangan `if / else`

Di Go, pernyataan `if` **tidak membutuhkan tanda kurung `()`** di sekitar kondisi, namun **kurung kurawal `{}` wajib ditulis** meskipun isinya hanya satu baris.

```go
messageLength := 10
maxMessageLength := 20

if messageLength <= maxMessageLength {
	fmt.Println("Message sent")
} else {
	fmt.Println("Message not sent")
}
```

### *Short Statement* di Dalam `if`

Go juga mendukung deklarasi variabel sementara langsung di dalam baris `if`. Variabel tersebut hanya hidup (*scoped*) di dalam blok `if` dan `else`-nya, sehingga ruang lingkup tetap bersih:

```go
if messageLength := len(messageText); messageLength <= maxMessageLength {
	fmt.Println("Message sent")
} else {
	fmt.Println("Message too long:", messageLength)
}
```

## 2. Tagless `switch`

Selain `switch nilai { ... }`, Go menyediakan ***tagless switch*** (`switch` tanpa ekspresi setelah kata kunci `switch`). Bentuk ini setara dengan `switch true` dan sangat idiomatis untuk menggantikan rantai `if / else if` yang panjang.

Contoh pada `printPrimes` di `continue-and-break.go`:

```go
switch {
case candidate == 2:
	fmt.Println(candidate)
	continue
case candidate%2 == 0:
	continue
}
```

### Keunggulan `switch` di Go

- **Otomatis berhenti (*implicit break*)**: Di Go, setiap `case` berhenti secara otomatis tanpa perlu menulis `break` (berbeda dengan C, Java, atau JavaScript).
- Jika benar-benar ingin lanjut ke `case` berikutnya, Go menyediakan kata kunci eksplisit `fallthrough` (jarang dipakai).

| Aspek | `if / else if / else` | Tagless `switch` |
| --- | --- | --- |
| Kondisi | Ekspresi boolean bebas | Ekspresi boolean bebas di tiap `case` |
| Keterbacaan | Cocok untuk 1–2 cabang sederhana | Lebih rapi untuk banyak cabang kondisi |
| Perilaku `break` | `break` langsung keluar dari loop luar | `break` hanya keluar dari blok `switch`! |

## 3. Variasi Perulangan `for` di Go

Go sengaja hanya memiliki **satu** kata kunci perulangan, yaitu `for`. Tidak ada `while` atau `do-while`. Semua pola perulangan ditulis menggunakan variasi `for`.

| Pola `for` | Sintaks | Contoh di Folder Ini | Kegunaan Utama |
| --- | --- | --- | --- |
| **Standard `for`** | `for init; condition; post { ... }` | `bulkSend` (`loops-intro.go`) | Jumlah iterasi sudah diketahui sejak awal. |
| **Omit condition** | `for init; ; post { ... }` | `maxMessages` (`omit-condition.go`) | Kondisi berhenti dievaluasi di tengah body lewat `return` atau `break`. |
| **While-style `for`** | `for condition { ... }` | `getMaxMessagesToSend` (`while-loop.go`) | Mengulang selama kondisi masih `true` (pengganti `while`). |
| **Infinite loop** | `for { ... }` | — | Server loop / worker yang berhenti hanya lewat `break` atau `return`. |

### a. Standard `for` (`loops-intro.go`)

Terdiri dari 3 bagian: inisialisasi (`index := 0`), kondisi (`index < messageCount`), dan *post statement* (`index++`).

```go
for index := 0; index < messageCount; index++ {
	totalCost += 1 + (float64(index) * 0.01)
}
```

### b. Menghilangkan Kondisi / *Omit Condition* (`omit-condition.go`)

Bagian kondisi di tengah dapat dikosongkan sehingga loop berjalan terus sampai dihentikan secara eksplisit menggunakan `return` atau `break`. Pada `maxMessages`, total biaya baru diketahui setelah penambahan di dalam tubuh loop:

```go
for index := 0; ; index++ {
	totalCost += 1 + (float64(index) * 0.01)

	if totalCost > threshold {
		return index
	}
}
```

### c. While-Style `for` (`while-loop.go`)

Ketika bagian inisialisasi dan *post statement* dihilangkan, `for` berperilaku persis seperti `while` di bahasa lain:

```go
for actualCostInPennies <= float64(maxCostInPennies) {
	maxMessagesToSend++
	actualCostInPennies *= costMultiplier
}
```

## 4. Urutan Kondisi Modulo pada FizzBuzz

Pada latihan `printFizzBuzz` (`fizzbuzz.go`), angka `1` sampai `100` diperiksa menggunakan operator sisa bagi / modulo (`%`). **Urutan pengecekan kondisi sangat menentukan kebenaran hasil**:

```go
for number := 1; number < 101; number++ {
	if number%3 == 0 && number%5 == 0 {
		fmt.Println("fizzbuzz")
	} else if number%3 == 0 {
		fmt.Println("fizz")
	} else if number%5 == 0 {
		fmt.Println("buzz")
	} else {
		fmt.Println(number)
	}
}
```

> **Kenapa kondisi paling spesifik harus di atas?**
> Angka seperti `15` habis dibagi `3` **sekaligus** habis dibagi `5`. Jika `if number%3 == 0` ditaruh paling atas, cabang pertama langsung bernilai `true` dan mencetak `"fizz"`, sehingga cabang `fizzbuzz` tidak akan pernah tercapai.

## 5. `continue` vs. `break` dan Optimasi Bilangan Prima

Pada `printPrimes` (`continue-and-break.go`), kedua kata kunci kontrol loop ini digunakan bersama untuk mempercepat pencarian bilangan prima:

- **`continue`**: Langsung menghentikan iterasi saat ini dan **melompat ke iterasi berikutnya** (menjalankan *post statement* lalu mengecek kondisi loop). Contoh: melewati semua bilangan genap selain `2`.
- **`break`**: Langsung **menghentikan seluruh perulangan** terdalam tempat `break` berada. Contoh: segera menghentikan loop pengecekan `divisor` begitu satu faktor pembagi ditemukan.

```mermaid
flowchart TD
    Start["Mulai iterasi for (candidate)"] --> CheckEven{"candidate genap (> 2)?"}
    CheckEven -- "Ya" --> ContinueStep["continue: lompat ke candidate berikutnya"]
    ContinueStep --> Start
    CheckEven -- "Tidak" --> InnerLoop["Loop dalam (divisor = 3; divisor*divisor <= candidate)"]
    InnerLoop --> CheckDiv{"candidate % divisor == 0?"}
    CheckDiv -- "Ya" --> BreakStep["isPrime = false; break loop dalam"]
    CheckDiv -- "Tidak" --> NextDiv["Lanjut divisor berikutnya"]
    NextDiv --> InnerLoop
    BreakStep --> PrintCheck{"isPrime == true?"}
    InnerLoop -- "Selesai tanpa faktor" --> PrintCheck
    PrintCheck -- "Ya" --> PrintPrime["Cetak bilangan prima"]
```

> **Catatan Optimasi (`divisor*divisor <= candidate`)**: Kita hanya perlu memeriksa pembagi sampai $\sqrt{\text{candidate}}$. Jika sebuah bilangan punya faktor lebih besar dari akar kuadratnya, pasti ada pasangan faktor lain yang lebih kecil atau sama dengan akar kuadratnya.

## 6. Gotcha Penting: `break` di Dalam `switch` vs. `for`

Ini adalah salah satu jebakan paling klasik bagi programmer Go:

- **`continue`** di dalam `switch` tetap mengacu ke **`for` loop pembungkusnya** (aman digunakan seperti pada `continue-and-break.go`).
- **`break`** di dalam `switch` **hanya keluar dari blok `switch`**, **BUKAN** keluar dari `for` loop yang membungkusnya!

```go
// SALAH jika tujuannya menghentikan for loop:
for divisor := 3; divisor*divisor <= candidate; divisor++ {
	switch {
	case candidate%divisor == 0:
		isPrime = false
		break // HANYA keluar dari switch, for loop tetap jalan!
	}
}
```

### Solusi yang Benar

1. **Gunakan `if` di dalam `for`** jika ingin `break` menghentikan loop (seperti pada `continue-and-break.go`).
2. **Gunakan *labeled break*** jika benar-benar harus keluar dari loop tertentu dari dalam `switch` atau *nested loop*:

```go
divisorLoop:
for divisor := 3; divisor*divisor <= candidate; divisor++ {
	switch {
	case candidate%divisor == 0:
		isPrime = false
		break divisorLoop // Keluar dari for loop berlabel divisorLoop
	}
}
```

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal yang memanggil seluruh fungsi latihan alur kontrol di `control-flow/`.
- `conditionals.go` — latihan percabangan `if / else` untuk memvalidasi panjang pesan (`runConditionalsExercise`).
- `loops-intro.go` — latihan perulangan `for` standar untuk menghitung total biaya pengiriman massal (`bulkSend`, `runLoopsIntroExercise`).
- `omit-condition.go` — latihan `for` tanpa kondisi tengah dengan penghentian lewat `return` (`maxMessages`, `runOmitConditionExercise`).
- `while-loop.go` — latihan perulangan bergaya `while` menggunakan `for condition` (`getMaxMessagesToSend`, `runWhileLoopExercise`).
- `fizzbuzz.go` — latihan klasik FizzBuzz dengan urutan kondisi modulo yang tepat (`printFizzBuzz`, `runFizzBuzzExercise`).
- `continue-and-break.go` — latihan *tagless* `switch`, `continue`, dan `break` untuk mencetak bilangan prima (`printPrimes`, `runContinueAndBreakExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./control-flow
```
