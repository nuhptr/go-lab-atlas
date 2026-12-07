# Data Structures — Maps di Go

Ringkasan lengkap mengenai struktur data *key-value* (`map[K]V`) di Go: cara inisialisasi yang aman, bahaya *nil map write panic*, operasi CRUD dengan *comma-ok idiom* dan `delete()`, pola penghitungan frekuensi (*counting pattern*), batasan tipe kunci (*comparable keys*), hingga pengelolaan *nested maps*.

## 1. Pengenalan & Inisialisasi `map[K]V`

`map` di Go adalah implementasi *hash table* bawaan yang memetakan kunci bertipe `K` ke nilai bertipe `V` dengan waktu pencarian rata-rata $O(1)$.

Ada tiga cara umum menginisialisasi map yang siap pakai:

```go
// 1. Menggunakan make() — umum saat ukuran awal belum pasti (seperti di maps-intro.go)
users := make(map[string]directoryUser)

// 2. Menggunakan make() dengan hint kapasitas awal — mengurangi rehashing
preallocatedUsers := make(map[string]directoryUser, 100)

// 3. Menggunakan map literal — cocok saat data awal sudah diketahui (seperti di mutating-maps.go)
statusByName := map[string]bool{
	"john":    true,
	"breanna": false,
}
```

## 2. Gotcha Kritis: `nil` Map vs. Map Terinisialisasi

*Zero value* dari tipe `map[K]V` adalah `nil`. Perilaku operasi pada `nil` map sangat penting dipahami karena menulis ke `nil` map langsung memicu **runtime panic**:

| Operasi | `nil` Map (`var users map[string]int`) | Map Terinisialisasi (`make` / `{}`) |
| --- | --- | --- |
| **Read (`users["john"]`)** | Aman — mengembalikan *zero value* (`0`, `""`, `false`). | Aman — mengembalikan nilai asli atau *zero value*. |
| **`len(users)`** | Aman — mengembalikan `0`. | Aman — mengembalikan jumlah pasangan key-value. |
| **`delete(users, "john")`** | Aman (*no-op*). | Aman — menghapus entri jika ada. |
| **Write (`users["john"] = 1`)** | **PANIC!** (`assignment to entry in nil map`) | Aman — menambah atau memperbarui entri. |

> **Aturan Emas:** Jangan pernah menulis ke variabel map hasil deklarasi `var myMap map[K]V` sebelum menginisialisasinya dengan `make(map[K]V)` atau literal `map[K]V{}`.

## 3. Operasi CRUD, *Comma-Ok Idiom*, dan `delete()`

### Insert, Update, dan Read

```go
// Insert atau Update (jika key sudah ada, nilainya ditimpa)
users["John"] = directoryUser{name: "John", phoneNumber: 14355550987}

// Read langsung (mengembalikan zero value jika key tidak ada)
johnUser := users["John"]
```

### Memeriksa Keberadaan Kunci (*Comma-Ok Idiom*)

Karena membaca kunci yang tidak ada tetap mengembalikan *zero value* (misalnya `0` untuk `int` atau struct kosong untuk `directoryUser`), gunakan **comma-ok idiom** untuk membedakan kunci yang benar-benar ada vs. tidak ada (seperti pada `deleteIfNecessary` di `mutating-maps.go`):

```go
targetUser, exists := users[name]
if !exists {
	return false, errors.New("not found")
}
```

### Menghapus Elemen dengan `delete()`

```go
delete(users, name)
```

- `delete(mapVar, key)` tidak mengembalikan nilai dan **aman dipanggil** meski `key` tidak ada di dalam map.
- Karena map bersifat *reference-like* (nilai map menyimpan pointer ke struktur hash internal), perubahan (`insert`, `update`, `delete`) yang dilakukan di dalam fungsi akan langsung memengaruhi map milik pemanggil tanpa perlu mengirim `*map[K]V`.

## 4. Urutan Iterasi Map & Cara Mengurutkannya

Urutan iterasi `for key, value := range users` di Go **sengaja diacak (*non-deterministic*)** oleh runtime agar developer tidak bergantung pada urutan internal hash table.

Jika output membutuhkan urutan yang konsisten (seperti pada `runMutatingMapsExercise` di `mutating-maps.go`), kumpulkan semua kunci ke dalam slice lalu urutkan dengan package `sort`:

```go
keys := make([]string, 0, len(users))
for name := range users {
	keys = append(keys, name)
}

sort.Strings(keys)

for _, name := range keys {
	fmt.Println(" - ", name)
}
```

## 5. Pola Penghitungan Frekuensi (*Counting Pattern*)

Map dengan nilai `int` (`map[string]int`) sangat ideal untuk menghitung frekuensi kemunculan data (seperti `getUserIDCounts` di `maps-count.go`):

```go
func getUserIDCounts(userIdentifiers []string) map[string]int {
	countMap := map[string]int{}

	for _, identifier := range userIdentifiers {
		// Karena zero value int adalah 0, ekspresi ++ langsung aman
		// meskipun kunci identifier belum pernah ada sebelumnya.
		countMap[identifier]++
	}

	return countMap
}
```

Pada `maps-count.go`, inisialisasi `if _, exists := countMap[identifier]; !exists { countMap[identifier] = 0 }` ditulis secara eksplisit untuk memperjelas konsep, namun secara perilaku Go sudah otomatis memperlakukan kunci yang belum ada sebagai `0` sebelum melakukan `++`.

## 6. Batasan Tipe Kunci (*Comparable Key Constraints*)

Tidak semua tipe data di Go boleh dijadikan kunci (`K`) pada `map[K]V`. Tipe kunci wajib bersifat ***comparable*** — artinya mendukung operator kesetaraan `==` dan `!=`.

| Boleh Jadi Key (`comparable`) | Tidak Boleh Jadi Key (*Non-comparable*) |
| --- | --- |
| `string`, `bool`, seluruh tipe numerik (`int`, `float64`, `rune`, dll.) | `slice` (`[]T`) |
| `pointer` (`*T`), `channel` | `map` (`map[K]V`) |
| `array` (`[N]T`) jika elemennya *comparable* | `func` |
| `struct` yang **semua** field-nya *comparable* | `struct` yang mengandung field bertipe `slice`, `map`, atau `func` |

> **Tip:** Jika ingin mengelompokkan data berdasarkan kombinasi beberapa nilai (misalnya pasangan `country` dan `city`), kita bisa memakai `struct` komposit sebagai kunci (`map[LocationKey]int`) tanpa perlu menggabungkan string manual dengan pemisah.

## 7. *Nested Maps* (`map[K1]map[K2]V`)

*Nested map* memetakan sebuah kunci ke map lain di dalamnya, misalnya `map[rune]map[string]int` pada `getNameCounts` di `nested-maps.go` untuk mengelompokkan frekuensi nama berdasarkan huruf awal.

**Gotcha utama *nested map*:** Menginisialisasi *outer map* saja (`make(map[rune]map[string]int)`) **tidak** otomatis menginisialisasi *inner map*. Nilai awal setiap *inner map* masih `nil`, sehingga wajib diinisialisasi terlebih dahulu sebelum diisi:

```mermaid
flowchart TD
    Start["Terima nama baru"] --> CheckOuter{"Apakah outerMap[firstLetter] sudah ada?"}
    CheckOuter -- "Belum" --> InitInner["Inisialisasi: outerMap[firstLetter] = make(map[string]int)"]
    CheckOuter -- "Sudah" --> Increment["Tambah counter: outerMap[firstLetter][name]++"]
    InitInner --> Increment
```

```go
nameCounts := make(map[rune]map[string]int)

for _, name := range names {
	firstLetter := rune(name[0])

	// Wajib inisialisasi inner map sebelum menulis kunci di dalamnya.
	if _, exists := nameCounts[firstLetter]; !exists {
		nameCounts[firstLetter] = make(map[string]int)
	}

	nameCounts[firstLetter][name]++
}
```

## 8. Ringkasan Gotcha & Best Practices

- **Field `struct` di dalam map tidak bisa dimutasi langsung:** `users["john"].phoneNumber = 123` akan gagal dikompilasi karena nilai di dalam map tidak *addressable* (lokasi memorinya bisa berpindah saat *rehashing*). Solusinya: baca struct ke variabel lokal, ubah field-nya, lalu simpan kembali (`user := users["john"]; user.phoneNumber = 123; users["john"] = user`), atau simpan pointer (`map[string]*directoryUser`).
- **Tidak aman untuk akses konkuren (*not concurrency-safe*):** Membaca dan menulis map yang sama secara bersamaan dari beberapa goroutine menyebabkan *fatal runtime error*. Gunakan `sync.Mutex` / `sync.RWMutex` atau `sync.Map` saat bekerja dengan konkurensi.
- **Perhatikan kunci `string` kosong atau UTF-8:** Pada `nested-maps.go`, `rune(name[0])` mengambil byte pertama (cocok untuk ASCII). Untuk teks Unicode/UTF-8 penuh (misalnya aksara non-Latin atau emoji), konversi dulu ke `[]rune(name)` atau gunakan `utf8.DecodeRuneInString`.

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan bab maps secara berurutan.
- `maps-intro.go` — latihan inisialisasi `make(map[string]directoryUser)`, pengisian nilai bertipe struct, dan validasi ukuran input (`directoryUser`, `getUserMap`, `runMapsIntroExercise`).
- `mutating-maps.go` — latihan *comma-ok idiom*, penghapusan bersyarat dengan `delete()`, dan pengurutan kunci map menggunakan `sort.Strings` (`deletableUser`, `deleteIfNecessary`, `runMutatingMapsExercise`).
- `maps-count.go` — latihan pola *frequency counter* `map[string]int` terhadap 10.000 prefix hash MD5 (`getUserIDCounts`, `runMapsCountExercise`).
- `nested-maps.go` — latihan *nested map* `map[rune]map[string]int` beserta inisialisasi *inner map* untuk menghitung frekuensi nama berdasarkan huruf awal (`getNameCounts`, `getSampleNames`, `runNestedMapsExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./data-structures/maps
```
