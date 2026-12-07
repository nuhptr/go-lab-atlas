# Data Structures — Arrays & Slices di Go

Ringkasan lengkap mengenai struktur data koleksi berurutan di Go: perbedaan *fixed-size array* dan *dynamic slice*, cara kerja *backing array* bersama `make`, `len`, dan `cap`, fungsi *variadic*, perilaku `append`, matriks dua dimensi (`[][]T`), hingga iterasi idiomatis dengan `for-range`.

## 1. Array Berukuran Tetap vs. Slice Dinamis

Di Go, **array** dan **slice** adalah dua tipe berbeda. Ukuran array merupakan bagian dari tipe datanya (`[3]string` berbeda tipe dengan `[4]string`), sedangkan **slice** (`[]string`) adalah pembungkus dinamis yang berdiri di atas sebuah *backing array*.

| Aspek | Array (`[N]T`) | Slice (`[]T`) |
| --- | --- | --- |
| **Ukuran** | Tetap saat kompilasi (*fixed-size*). | Dinamis saat runtime (bisa bertambah dengan `append`). |
| **Semantik Pengiriman** | *Value type* — seluruh elemen disalin saat dikirim ke fungsi. | *Slice header* (pointer, `len`, `cap`) yang disalin; data menunjuk ke *backing array* yang sama. |
| **Zero Value** | Array berisi *zero value* di setiap elemen. | `nil` (`len == 0`, `cap == 0`). |
| **Penggunaan Umum** | Jarang dipakai langsung kecuali ukuran benar-benar konstan (misalnya `[3]string` pada `arrays.go`). | Standar sehari-hari untuk hampir semua koleksi berurutan di Go. |

### Membuat Slice dari Array (*Slicing*)

Ekspresi *slicing* menggunakan rentang **setengah terbuka** (`[low:high]`) — indeks `low` ikut disertakan, sedangkan indeks `high` **tidak** ikut disertakan:

```go
allMessages := [3]string{
	"click here to sign up",
	"pretty please click here",
	"we beg you to sign up",
}

proMessages := allMessages[:]   // Seluruh elemen: indeks 0, 1, 2
freeMessages := allMessages[0:2] // Hanya indeks 0 dan 1 (high tidak termasuk)
```

Pola ini digunakan pada `getMessageWithRetriesForPlan` di `slices.go` untuk membatasi jumlah pesan *retry* sesuai paket langganan (`planPro` vs. `planFree`).

## 2. Anatomi Slice: *Backing Array*, `len()`, dan `cap()`

Secara internal, sebuah slice terdiri dari tiga komponen kecil (*slice header*):

1. **Pointer** — alamat elemen pertama slice di dalam *backing array*.
2. **Length (`len`)** — jumlah elemen yang saat ini bisa diakses pada slice.
3. **Capacity (`cap`)** — jumlah maksimal elemen dari posisi pointer awal hingga akhir *backing array* sebelum perlu realokasi memori baru.

```mermaid
flowchart LR
    Header["Slice Header (ptr, len=2, cap=3)"] --> Backing["Backing Array: [0: msg1 | 1: msg2 | 2: msg3]"]
```

### Alokasi Slice dengan `make([]T, length, capacity)`

Jika kita ingin membuat slice tanpa mendeklarasikan array secara manual, gunakan fungsi bawaan `make`:

```go
// Membuat slice dengan len = 3 dan cap = 3 (berisi zero value 0.0)
messageCosts := make([]float64, len(messages))

// Membuat slice dengan len = 0 dan cap = 10 (siap diisi via append tanpa realokasi awal)
bufferedCosts := make([]float64, 0, 10)
```

> **Best Practice:** Jika jumlah elemen akhir sudah diketahui (seperti pada `getMessageCosts` di `make-slices.go`), langsung alokasikan dengan `make([]T, len(input))` agar Go hanya melakukan satu kali alokasi memori tanpa realokasi berulang.

## 3. Fungsi *Variadic* (`...T`) & Operator *Spread* (`slice...`)

Fungsi *variadic* memungkinkan pemanggil mengirim nol, satu, atau banyak argumen dengan tipe yang sama. Di dalam tubuh fungsi, parameter *variadic* otomatis bertipe **slice** (`[]T`).

```go
func sumNumbers(numbers ...float64) float64 {
	totalSum := 0.0
	for index := 0; index < len(numbers); index++ {
		totalSum += numbers[index]
	}

	return totalSum
}
```

### Aturan & Operator *Spread*

- Parameter *variadic* **wajib berada di posisi paling akhir** dalam daftar parameter fungsi.
- Jika data sudah berbentuk slice, gunakan **operator *spread*** (`...` di belakang nama slice) untuk membongkarnya menjadi argumen individual (seperti pada `testSumNumbers` di `variadic-functions.go`):

```go
monthlyCosts := []float64{1.0, 2.0, 3.0}
totalBill := sumNumbers(monthlyCosts...)
```

## 4. `append()` dan Gotcha Realokasi *Backing Array*

Fungsi bawaan `append(slice, element...)` menambahkan satu atau lebih elemen ke akhir slice dan mengembalikan *slice header* terbaru:

```go
costsByDay := []float64{}
for currentCost.day >= len(costsByDay) {
	costsByDay = append(costsByDay, 0.0)
}
```

### Bagaimana `append()` Bekerja di Balik Layar?

- Jika `len(slice) < cap(slice)`: elemen baru langsung ditulis ke slot kosong di *backing array* yang sama, lalu `len` bertambah.
- Jika `len(slice) == cap(slice)`: Go runtime mengalokasikan *backing array* baru yang lebih besar (umumnya sekitar 2× kapasitas untuk slice kecil), menyalin seluruh elemen lama ke sana, lalu menambahkan elemen baru.

### Gotcha Klasik: *Shared Backing Array* & Lupa Assign Ulang

1. **Selalu simpan kembali hasil `append` ke variabel yang sama** (`slice = append(slice, item)`). Mengabaikan nilai kembaliannya membuat perubahan hilang ketika terjadi realokasi.
2. **Hati-hati berbagi *backing array*:** Jika dua slice berasal dari array yang sama dan masih ada kapasitas tersisa, `append` pada slice pertama bisa **menimpa elemen** pada slice kedua:

```go
baseNumbers := make([]int, 3, 5) // len=3, cap=5 -> [0, 0, 0]
firstSlice := baseNumbers[:2]    // len=2, cap=5 -> menunjuk array yang sama
firstSlice = append(firstSlice, 99)
// baseNumbers[2] ikut berubah menjadi 99!
```

Untuk mencegah efek samping tersebut, gunakan `copy()` ke slice baru atau *full slice expression* `baseNumbers[0:2:2]` untuk membatasi `cap` sehingga `append` memaksa alokasi *backing array* baru.

## 5. Slice Dua Dimensi (Matriks `[][]T`)

Struktur grid atau matriks di Go direpresentasikan sebagai **slice di dalam slice** (`[][]int`). Setiap elemen baris adalah slice mandiri yang perlu dibuat satu per satu (seperti pada `createMatrix` di `matrix-slices.go`):

```go
func createMatrix(rows, columns int) [][]int {
	matrix := make([][]int, 0, rows)

	for rowIndex := 0; rowIndex < rows; rowIndex++ {
		row := make([]int, 0, columns)
		for columnIndex := 0; columnIndex < columns; columnIndex++ {
			row = append(row, rowIndex*columnIndex)
		}
		matrix = append(matrix, row)
	}

	return matrix
}
```

Karena setiap baris adalah slice independen, panjang tiap baris tidak harus seragam (*jagged slice*), meskipun pada matriks standar biasanya semua baris memiliki panjang yang sama.

## 6. Perulangan `for index, value := range slice`

Pola paling idiomatis untuk menelusuri slice di Go adalah `for-range`, seperti pada `indexOfFirstBadWord` di `range-loop.go`:

```go
for wordIndex, word := range messageWords {
	for _, badWord := range badWords {
		if word == badWord {
			return wordIndex
		}
	}
}
```

### Variasi & Gotcha `for-range`

| Bentuk | Kegunaan |
| --- | --- |
| `for index, value := range items` | Membutuhkan indeks dan salinan nilai elemen. |
| `for _, value := range items` | Hanya butuh nilai; *blank identifier* (`_`) membuang indeks agar tidak kena error *unused variable*. |
| `for index := range items` | Hanya membutuhkan indeks (berguna jika ingin memodifikasi elemen langsung). |

> **Gotcha Penting:** Variabel `value` pada `for _, value := range items` adalah **salinan** (*copy*) dari elemen slice. Mengubah `value = "baru"` **tidak akan mengubah** isi `items`. Untuk memodifikasi elemen asli di tempat, gunakan indeks: `items[index] = "baru"`.

## 7. Ringkasan Gotcha & Best Practices

- **`nil` slice vs. empty slice:** `var items []string` (*nil slice*) dan `items := []string{}` (*empty slice*) sama-sama memiliki `len == 0` dan aman dipakai dengan `append` maupun `range`. Gunakan `var items []string` untuk hemat alokasi, kecuali ketika serialisasi JSON mengharuskan `[]` alih-alih `null`.
- **Pre-alokasi dengan `make`:** Ketika ukuran akhir sudah bisa diperkirakan, gunakan `make([]T, 0, expectedSize)` atau `make([]T, expectedSize)` untuk mengurangi tekanan pada *garbage collector*.
- **Waspada *memory leak* dari sub-slice:** Membuat sub-slice kecil dari slice raksasa (`small := hugeSlice[:5]`) tetap menahan seluruh *backing array* raksasa di memori selama `small` masih hidup. Salin ke slice baru dengan `copy()` jika hanya butuh sebagian kecil data.

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan bab slices secara berurutan.
- `arrays.go` — latihan array berukuran tetap `[3]string`, iterasi dengan `len()`, dan `break` (`getArrayMessageWithRetries`, `sendArrayMessage`, `runArraysExercise`).
- `slices.go` — latihan membuat slice dari *backing array* dengan ekspresi `[:]` dan `[0:2]` serta penanganan error (`getMessageWithRetriesForPlan`, `runSlicesExercise`).
- `make-slices.go` — latihan alokasi slice menggunakan `make([]float64, len(messages))` untuk menghitung biaya pesan (`getMessageCosts`, `runMakeSlicesExercise`).
- `variadic-functions.go` — latihan fungsi *variadic* `...float64` dan penerusan slice memakai operator *spread* `numbers...` (`sumNumbers`, `testSumNumbers`, `runVariadicFunctionsExercise`).
- `append.go` — latihan pertumbuhan slice dinamis menggunakan `append()` untuk mengelompokkan biaya harian (`dailyCost`, `getCostsByDay`, `runAppendExercise`).
- `matrix-slices.go` — latihan membentuk matriks perkalian dua dimensi `[][]int` (`createMatrix`, `runMatrixSlicesExercise`).
- `range-loop.go` — latihan iterasi slice menggunakan `for-range` dan *blank identifier* `_` untuk mendeteksi kata terlarang (`indexOfFirstBadWord`, `runRangeLoopExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./data-structures/slices
```
