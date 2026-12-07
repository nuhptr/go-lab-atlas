# Memory & Pointers di Go

Ringkasan lengkap mengenai cara kerja memori dan pointer di Go: mekanisme *pass by value*, operator `&` (*address-of*) dan `*` (*dereference*), pencegahan *nil pointer dereference panic*, serta pemilihan antara *pointer receiver* dan *value receiver* pada method struct.

## 1. *Pass by Value* vs. Mengapa Pointer Dibutuhkan?

Secara default, **semua pengiriman argumen di Go bersifat *pass by value*** — artinya Go selalu membuat **salinan** (*copy*) dari nilai yang dikirim ke fungsi (seperti `sendMessage(message Message)` di `pointers-intro.go`).

Jika fungsi mengubah parameter salinan tersebut, variabel asli di sisi pemanggil **tidak ikut berubah**. Di sinilah **pointer** berperan, terutama untuk dua kebutuhan utama:

1. **Mutasi *in-place* (mengubah nilai asli):** Memungkinkan fungsi atau method mengubah data asli di alamat memori pemanggil (misalnya `removeProfanity` di `pointers-practice.go`).
2. **Efisiensi memori pada struct besar:** Mengirim alamat memori (biasanya hanya 8 byte pada arsitektur 64-bit) jauh lebih murah daripada menyalin struct berukuran besar berulang kali.

## 2. Operator `&` (*Address-Of*) dan `*` (*Dereference*)

Pointer adalah variabel yang menyimpan **alamat memori** dari variabel lain, bukan nilainya secara langsung.

| Sintaks | Nama / Peran | Contoh | Makna |
| --- | --- | --- | --- |
| `*T` | Tipe pointer | `var messagePointer *string` | Tipe data pointer yang menunjuk ke nilai bertipe `T`. |
| `&variable` | *Address-of operator* | `messagePointer = &message` | Mengambil alamat memori dari `message`. |
| `*pointer` | *Dereference operator* | `text := *messagePointer` | Membaca atau menulis nilai asli di alamat yang ditunjuk `messagePointer`. |

```mermaid
flowchart LR
    PointerVar["message (*string) = 0xc000010250"] --> MemoryCell["Alamat 0xc000010250: 'well shoot'"]
```

### Contoh Mutasi Nilai Melalui Pointer (`pointers-practice.go`)

```go
func removeProfanity(message *string) {
	// 1. Dereference untuk membaca string asli di memori
	messageValue := *message
	messageValue = strings.ReplaceAll(messageValue, "dang", "****")
	messageValue = strings.ReplaceAll(messageValue, "shoot", "*****")
	messageValue = strings.ReplaceAll(messageValue, "heck", "****")

	// 2. Dereference untuk menulis kembali hasil sensor ke alamat asli
	*message = messageValue
}

// Pemanggil mengirim alamat variabel menggunakan operator &
text := "well shoot, this is awful"
removeProfanity(&text) // text berubah menjadi "well *****, this is awful"
```

## 3. *Nil Pointer Dereference Panic* & Defensive Guard

*Zero value* dari tipe pointer apa pun (`*string`, `*int`, `*Message`) adalah **`nil`**, yang berarti pointer tersebut **belum menunjuk ke alamat memori mana pun**.

Jika program mencoba melakukan *dereference* (`*message`) saat `message == nil`, Go akan langsung crash dengan runtime panic:

```text
panic: runtime error: invalid memory address or nil pointer dereference
```

### Pola Pencegahan (*Nil Guard*)

Selalu periksa apakah pointer bernilai `nil` di awal fungsi sebelum mengakses nilainya (seperti pada `removeProfanitySafely` di `nil-dereference.go`):

```go
func removeProfanitySafely(message *string) {
	// Guard defensif: keluar lebih awal agar tidak terjadi nil dereference panic.
	if message == nil {
		return
	}

	messageValue := *message
	messageValue = strings.ReplaceAll(messageValue, "dang", "****")
	*message = messageValue
}
```

## 4. *Pointer Receiver* vs. *Value Receiver* pada Method Struct

Pada method struct, *receiver* dapat didefinisikan sebagai **value receiver** `(currentEmail email)` atau **pointer receiver** `(currentEmail *email)`, seperti terlihat pada `pointer-receiver.go`:

```go
type email struct {
	message     string
	fromAddress string
	toAddress   string
}

// Pointer receiver: perubahan pada field bertahan setelah method selesai.
func (currentEmail *email) setMessage(newMessage string) {
	// Go melakukan automatic dereferencing; tidak perlu menulis (*currentEmail).message
	currentEmail.message = newMessage
}

// Value receiver: menerima salinan struct, cocok untuk operasi baca saja (read-only).
func (currentEmail email) print() {
	fmt.Println("message:", currentEmail.message)
	fmt.Println("fromAddress:", currentEmail.fromAddress)
	fmt.Println("toAddress:", currentEmail.toAddress)
}
```

### Kapan Memilih *Pointer Receiver* vs. *Value Receiver*?

| Kriteria | Pointer Receiver `(item *T)` | Value Receiver `(item T)` |
| --- | --- | --- |
| **Perlu mengubah field struct?** | **Wajib** pakai pointer receiver. | Tidak bisa mengubah instance asli (hanya mengubah salinan). |
| **Ukuran struct besar?** | Lebih efisien (menghindari penyalinan memori). | Kurang efisien karena seluruh field disalin setiap pemanggilan. |
| **Operasi *read-only* pada struct kecil?** | Boleh dipakai demi konsistensi tipe. | Sangat cocok dan aman dari mutasi tidak sengaja. |
| **Konsistensi dalam satu tipe** | Jika **salah satu** method butuh pointer receiver, biasanya semua method tipe tersebut disarankan memakai pointer receiver (terutama saat mengimplementasikan `interface`). | Cocok untuk tipe nilai kecil dan *immutable* (seperti `time.Time`). |

> **Kemudahan Sintaks Go:** Go secara otomatis menyesuaikan pemanggilan method antara nilai *addressable* dan pointer. Misalnya, variabel `draft := email{...}` tetap bisa memanggil `draft.setMessage("baru")` (Go otomatis mengubahnya menjadi `(&draft).setMessage("baru")`), dan pointer `draftPtr := &email{...}` tetap bisa memanggil `draftPtr.print()`.

## 5. Ringkasan Gotcha & Best Practices

- **Jangan asal memakai pointer untuk semua tipe:** Pointer sering membuat variabel berpindah alokasi dari *stack* ke *heap* (*escape analysis*), yang menambah beban kerja *garbage collector*. Untuk tipe kecil seperti `int`, `bool`, atau `string` *read-only*, *pass by value* biasanya lebih cepat dan lebih aman.
- **Tidak ada *pointer arithmetic* di Go:** Berbeda dengan C/C++, Go sengaja melarang operasi seperti `pointer++` demi menjaga *memory safety* dan mencegah bug memori liar.
- **Hati-hati pointer pada variabel loop atau *reused variable*:** Saat membuat slice berisi pointer (`[]*User`), pastikan setiap elemen menunjuk ke alokasi struct yang berbeda, bukan ke satu variabel yang sama berulang kali.
- **Selalu lindungi fungsi penerima pointer dengan `if pointer == nil`:** Terutama untuk fungsi publik/exported atau kode yang menerima data opsional (seperti hasil decode JSON dengan field nullable).

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan bab memori dan pointer secara berurutan.
- `pointers-intro.go` — pengantar pengiriman struct secara *pass by value* sebelum dibandingkan dengan pointer (`Message`, `sendMessage`, `runPointersIntroExercise`).
- `pointers-practice.go` — latihan operator `&` dan `*` untuk menyensor kata pada string secara *in-place* melalui pointer (`removeProfanity`, `testRemoveProfanity`, `runPointersPracticeExercise`).
- `nil-dereference.go` — latihan pencegahan *nil pointer dereference panic* menggunakan guard `if message == nil` (`removeProfanitySafely`, `testRemoveProfanitySafely`, `runNilDereferenceExercise`).
- `pointer-receiver.go` — latihan perbedaan *pointer receiver* (`setMessage`) untuk mutasi field struct dan *value receiver* (`print`) untuk operasi baca (`email`, `testEmailPointerReceiver`, `runPointerReceiverExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./memory-and-pointers
```
