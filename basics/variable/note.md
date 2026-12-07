# Basics — Panduan Format Verbs (`fmt`) di Go

Ringkasan lengkap mengenai **format verbs** (`%v`, `%s`, `%T`, `%d`, `%f`, `%q`, dan lainnya) yang digunakan bersama fungsi formatting dari package standar `fmt` di Go.

## 1. Perbedaan Fungsi `fmt`

| Fungsi | Kegunaan | Memproses Format Verb (`%v`, `%s`, dll.)? | Otomatis Tambah Newline (`\n`)? |
| --- | --- | --- | --- |
| `fmt.Print(...)` | Mencetak nilai langsung ke terminal (stdout). | Tidak | Tidak |
| `fmt.Println(...)` | Mencetak nilai dipisah spasi dan diakhiri baris baru. | Tidak | Ya |
| `fmt.Printf(format, ...)` | Mencetak teks terformat sesuai placeholder/verb. | **Ya** | Tidak (tambahkan `\n` manual) |
| `fmt.Sprintf(format, ...)` | Sama seperti `Printf`, tetapi mengembalikan hasil sebagai `string` (tidak langsung dicetak). | **Ya** | Tidak |

> **Catatan:** Jangan menaruh format verb seperti `%v` atau `%s` di dalam `fmt.Println` — teks verb akan tercetak mentah dan `go vet` akan memunculkan warning. Gunakan `fmt.Printf` atau `fmt.Sprintf`.

## 2. Daftar Format Verbs yang Paling Sering Dipakai

### Umum (General)

| Verb | Fungsi | Contoh Input | Contoh Output |
| --- | --- | --- | --- |
| `%v` | Menampilkan **nilai default** dari tipe apa pun (*value*). | `42`, `true`, `"Go"` | `42`, `true`, `Go` |
| `%+v` | Khusus `struct`, menampilkan nama field beserta nilainya. | `User{Name: "Doris"}` | `{Name:Doris}` |
| `%#v` | Menampilkan representasi sintaks Go lengkap (berguna saat debugging). | `User{Name: "Doris"}` | `main.User{Name:"Doris"}` |
| `%T` | Menampilkan **tipe data** dari variabel (*type*). | `42`, `0.02`, `"Go"` | `int`, `float64`, `string` |
| `%%` | Mencetak karakter persen (`%`) literal. | `100` dengan `"%d%%"` | `100%` |

### String & Karakter

| Verb | Fungsi | Contoh Input | Contoh Output |
| --- | --- | --- | --- |
| `%s` | Menampilkan `string` atau `[]byte` apa adanya. | `"Doris"` | `Doris` |
| `%q` | Menampilkan `string` dibungkus tanda kutip ganda (`"..."`) dengan karakter escape terlihat jelas. Sangat berguna untuk melihat string kosong `""`. | `""`, `"Halo\n"` | `""`, `"Halo\n"` |
| `%c` | Menampilkan karakter Unicode dari tipe `rune` (`int32`). | `'A'` (`65`) | `A` |

### Bilangan Bulat (Integer)

| Verb | Fungsi | Contoh Input | Contoh Output |
| --- | --- | --- | --- |
| `%d` | Menampilkan bilangan bulat dalam basis 10 (desimal). | `42` | `42` |
| `%b` | Menampilkan bilangan bulat dalam format biner (basis 2). | `10` | `1010` |
| `%o` | Menampilkan bilangan bulat dalam format oktal (basis 8). | `10` | `12` |
| `%x` / `%X` | Menampilkan heksadesimal (basis 16) huruf kecil / besar. | `255` | `ff` / `FF` |

### Bilangan Desimal (Floating-Point)

| Verb | Fungsi | Contoh Input | Contoh Output |
| --- | --- | --- | --- |
| `%f` | Menampilkan angka desimal (default 6 angka di belakang koma). | `0.08` | `0.080000` |
| `%.2f` | Membatasi presisi menjadi 2 angka di belakang koma (cocok untuk harga/mata uang). | `0.0856` | `0.09` |
| `%e` | Menampilkan dalam notasi ilmiah (*scientific notation*). | `1234.5` | `1.234500e+03` |
| `%g` | Otomatis memilih format `%f` atau `%e` yang paling ringkas. | `0.08` | `0.08` |

### Boolean & Pointer

| Verb | Fungsi | Contoh Input | Contoh Output |
| --- | --- | --- | --- |
| `%t` | Menampilkan nilai boolean (`true` atau `false`). | `true` | `true` |
| `%p` | Menampilkan alamat memori (*pointer*) dalam format heksadesimal. | `&username` | `0xc000010250` |

## 3. Pengaturan Lebar & Perataan (Width & Padding)

Format verb bisa dikombinasikan dengan angka lebar (*width*) untuk merapikan output tabel di terminal:

- `%10s` — rata kanan dengan lebar minimal 10 karakter (`"        Go"`).
- `%-10s` — rata kiri dengan lebar minimal 10 karakter (`"Go        "`).
- `%05d` — padding angka nol di depan hingga 5 digit (`00042`).

## 4. Contoh Penggunaan di Go

```go
package main

import "fmt"

func main() {
	username := "Doris"
	messageCount := 4
	totalCost := 0.08
	hasPermission := true

	fmt.Printf("User: %s (tipe: %T)\n", username, username)
	fmt.Printf("Quoted: %q\n", username)
	fmt.Printf("Jumlah pesan: %d | Total biaya: $%.2f\n", messageCount, totalCost)
	fmt.Printf("Status aktif: %t | Default verb: %v\n", hasPermission, totalCost)
}
```

Output:

```text
User: Doris (tipe: string)
Quoted: "Doris"
Jumlah pesan: 4 | Total biaya: $0.08
Status aktif: true | Default verb: 0.08
```

---

## 5. Tipe Data Mana yang Harus Dipilih? (*Which Type Should I Use?*)

Bagi developer yang terbiasa dengan bahasa yang hanya memiliki satu tipe angka (seperti `Number` di JavaScript), banyaknya pilihan tipe angka di Go sering kali terasa membingungkan.

### Utamakan Tipe "Default" (*Prefer "default" types*)

Masalah biasanya muncul ketika kita memakai tipe non-default (misalnya `uint16`), lalu ingin mengirimkannya ke fungsi yang menerima `int`. Akibatnya, kode dipenuhi *type cast* berulang seperti `int(myUint16)` yang membuat pengembangan lebih lambat dan kode sulit dibaca.

Kecuali ada alasan yang benar-benar kuat, biasakan selalu menggunakan tipe default berikut:

- `bool`
- `string`
- `int`
- `uint32`
- `byte`
- `rune`
- `float64`
- `complex128`

### Kapan Harus Memakai Tipe yang Lebih Spesifik?

Gunakan tipe yang lebih spesifik (misalnya `int8`, `int16`, `uint16`, `float32`, atau `uint64`) **hanya ketika**:

- Sangat peduli terhadap **performa** dan **penggunaan memori** (misalnya saat menulis aplikasi dengan sumber daya terbatas / *resource-constrained*).
- Kasus khusus seperti **`uint64`** ketika membutuhkan rentang bilangan bulat non-negatif (*unsigned integer*) yang sangat besar.
