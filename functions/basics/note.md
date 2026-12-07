# Functions Basics — Dasar-Dasar Fungsi di Go

Ringkasan konsep fundamental fungsi di Go: anatomi *function signature*, penulisan tipe parameter secara ringkas, mekanisme *pass by value*, *multiple return values*, penggunaan *blank identifier* (`_`), serta perbandingan *named return values* dengan *naked return* vs. *explicit return*.

## 1. Function Signature & Parameter Type Sharing

Di Go, nama parameter ditulis **sebelum** tipe datanya — berkebalikan dari C atau Java, namun jauh lebih mudah dibaca dari kiri ke kanan (*"firstString bertipe string"*).

```go
// Penulisan lengkap satu per satu (functions-intro.go)
func concat(firstString string, secondString string) string {
	return firstString + secondString
}
```

### Berbagi Tipe Parameter (*Parameter Type Sharing*)

Jika beberapa parameter yang **berurutan** memiliki tipe data yang sama, tipe datanya cukup ditulis sekali di parameter terakhir pada kelompok tersebut (seperti di `pass-by-value.go`):

```go
// sendsSoFar dan sendsToAdd keduanya bertipe int
func incrementSends(sendsSoFar, sendsToAdd int) int {
	return sendsSoFar + sendsToAdd
}
```

> **Catatan:** Berbagi tipe hanya berlaku untuk parameter yang bersebelahan dan bertipe identik. Jika tipenya berbeda, tulis masing-masing tipenya secara eksplisit: `func sendMessage(recipient string, retryCount int, isUrgent bool) error`.

## 2. Mekanisme *Pass by Value*

Di Go, **semua argumen fungsi selalu dikirim secara *pass by value*** — artinya fungsi menerima **salinan (*copy*)** dari nilai variabel asal, bukan variabel asalnya sendiri.

Konsekuensinya:
- Mengubah nilai parameter di dalam fungsi **tidak akan mengubah** variabel asli di pemanggil (*caller*).
- Untuk memperbarui variabel asli (tanpa menggunakan pointer), fungsi harus mengembalikan nilai baru dan pemanggil harus menugaskannya kembali (*reassign*), seperti pada `pass-by-value.go`:

```go
func incrementSends(sendsSoFar, sendsToAdd int) int {
	return sendsSoFar + sendsToAdd
}

func runPassByValueExercise() {
	sendsSoFar := 430
	const sendsToAdd = 25

	// Nilai kembalian WAJIB ditugaskan kembali agar sendsSoFar berubah.
	sendsSoFar = incrementSends(sendsSoFar, sendsToAdd)
	fmt.Println("you've sent", sendsSoFar, "messages")
}
```

```mermaid
flowchart LR
    Caller["Caller: sendsSoFar = 430"] -- "Salinan nilai (430, 25)" --> Func["incrementSends(430, 25)"]
    Func -- "Kembalikan nilai baru (455)" --> Reassign["sendsSoFar = 455"]
```

> **Best Practice:** Untuk tipe data sederhana (`int`, `float64`, `bool`, `string`) atau `struct` kecil, mengembalikan nilai baru jauh lebih bersih dan mudah diprediksi dibanding memutasi lewat pointer.

## 3. Multiple Return Values

Salah satu fitur khas Go adalah kemampuan fungsi untuk mengembalikan **lebih dari satu nilai** sekaligus. Daftar tipe kembalian ditulis di dalam tanda kurung `(...)`.

Contoh pada `getNames` di `ignoring-return-values.go`:

```go
func getNames() (string, string) {
	return "John", "Doe"
}
```

Di kode Go dunia nyata, *multiple return values* paling sering dipakai untuk pola idiomatis **`(hasil, error)`** atau **`(nilai, exists)`** (seperti lookup pada `map`).

## 4. Mengabaikan Nilai Kembalian dengan Blank Identifier (`_`)

Compiler Go sangat ketat: setiap variabel lokal yang dideklarasikan **wajib digunakan**, jika tidak program gagal dikompilasi (*compile error*: `declared and not used`).

Jika sebuah fungsi mengembalikan beberapa nilai namun kita hanya membutuhkan sebagian saja, gunakan ***blank identifier*** (`_`) untuk membuang nilai yang tidak dipakai secara aman (`ignoring-return-values.go`):

```go
// Hanya mengambil nama depan; nama belakang dibuang dengan _
firstName, _ := getNames()
fmt.Println("Welcome to Textio,", firstName)
```

> **Perhatian:** Jangan sembarangan mengabaikan nilai `error` dengan `_` di kode produksi! Pastikan selalu menangani error kecuali memang benar-benar aman untuk diabaikan.

## 5. Named Return Values: *Naked Return* vs. *Explicit Return*

Go mengizinkan kita memberi nama pada nilai kembalian langsung di *function signature*. Variabel *named return* ini:
1. Otomatis dideklarasikan di awal tubuh fungsi dengan ***zero value*** masing-masing tipenya (misalnya `0` untuk `int`, `""` untuk `string`).
2. Berfungsi sekaligus sebagai **dokumentasi** arti setiap nilai kembalian (sangat berguna jika ada beberapa return value bertipe sama seperti 3 buah `int`).

Contoh pada `yearsUntilEvents` (`named-return-values.go`) dan `yearsUntilEventsImplicit` (`explicit-named-returns.go`):

```go
func yearsUntilEvents(age int) (yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int) {
	yearsUntilAdult = 18 - age
	if yearsUntilAdult < 0 {
		yearsUntilAdult = 0
	}

	yearsUntilDrinking = 21 - age
	if yearsUntilDrinking < 0 {
		yearsUntilDrinking = 0
	}

	yearsUntilCarRental = 25 - age
	if yearsUntilCarRental < 0 {
		yearsUntilCarRental = 0
	}

	// Naked return (implisit): otomatis mengembalikan ketiga variabel named return
	return
}
```

Sedangkan versi ***explicit return*** tetap memberi nama pada signature, tetapi menuliskan variabel yang dikembalikan secara eksplisit pada pernyataan `return`:

```go
	// Explicit return: langsung jelas nilai apa saja yang dikembalikan
	return yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental
```

## 6. Kapan Memilih Explicit Return vs. Naked Return?

| Gaya Return | Kelebihan | Kekurangan / Risiko | Rekomendasi |
| --- | --- | --- | --- |
| **Unnamed return + explicit `return`** | Sederhana, jelas, standar mayoritas kode Go. | Kurang deskriptif jika banyak return bertipe sama. | **Default** untuk sebagian besar fungsi. |
| **Named return + explicit `return`** | Signature terdokumentasi dengan baik **dan** titik `return` tetap jelas. | Sedikit lebih panjang saat menulis `return`. | **Sangat direkomendasikan** untuk fungsi dengan banyak return value bertipe sama. |
| **Named return + naked `return`** | Ringkas untuk fungsi yang sangat pendek (5–10 baris). | Sulit dilacak di fungsi panjang; rawan bug jika terjadi *variable shadowing* di blok dalam. | Gunakan **hanya** pada fungsi pendek, atau hindari demi konsistensi. |

### Gotcha *Variable Shadowing* pada Naked Return

Jika di dalam blok `if` kamu tidak sengaja memakai `:=` dengan nama variabel yang sama dengan *named return*, Go akan menolak *naked return* dengan error kompilasi (`<var> is shadowed during return`), atau jika lolos di skenario lain bisa menyebabkan nilai yang dikembalikan tidak sesuai harapan. Menulis `return` secara eksplisit langsung menghilangkan kebingungan tersebut.

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan dasar fungsi di `functions/basics/`.
- `functions-intro.go` — latihan deklarasi fungsi dasar, parameter, dan return value (`concat`, `runFunctionsIntroExercise`).
- `pass-by-value.go` — latihan *parameter type sharing* dan mekanisme *pass by value* (`incrementSends`, `runPassByValueExercise`).
- `ignoring-return-values.go` — latihan *multiple return values* dan *blank identifier* `_` (`getNames`, `runIgnoringReturnValuesExercise`).
- `named-return-values.go` — latihan *named return values* dengan *naked return* (`yearsUntilEvents`, `runNamedReturnValuesExercise`).
- `explicit-named-returns.go` — latihan perbandingan return implisit (*naked return*) dan eksplisit pada *named return values* (`yearsUntilEventsImplicit`, `runExplicitNamedReturnsExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./functions/basics
```
