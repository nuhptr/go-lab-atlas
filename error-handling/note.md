# Error Handling di Go

Ringkasan konsep penanganan kesalahan (*error handling*) di Go: interface bawaan `error`, idiom pengecekan eksplisit `if err != nil`, pemformatan pesan error dengan `fmt.Sprintf` dan `fmt.Errorf`, pembuatan *custom error type*, serta penggunaan package standar `errors`.

## 1. Filosofi Error Handling di Go: *Errors Are Values*

Go **tidak memiliki mekanisme exception (`try / catch / throw`)** seperti Java, JavaScript, atau Python. Di Go, error diperlakukan sebagai **nilai biasa (*value*)** yang dikembalikan oleh fungsi melalui *multiple return values* — biasanya pada posisi terakhir `(hasil, error)`.

### Perbandingan Go (`if err != nil`) vs. Exceptions (`try / catch`)

| Aspek | Go (`error` sebagai nilai) | Bahasa dengan Exceptions (`try/catch`) |
| --- | --- | --- |
| Alur kontrol | Eksplisit & linear — kegagalan langsung terlihat di titik pemanggilan fungsi. | Implisit — exception bisa melompat melewati beberapa lapisan call stack. |
| Penanganan error | Diperiksa segera dengan `if sendError != nil` (*guard clause* / *early return*). | Ditangkap di blok `catch` yang bisa berada jauh dari sumber error. |
| Kondisi sukses | Nilai error dikembalikan sebagai `nil`. | Fungsi selesai tanpa melempar exception. |

Contoh pola idiomatis dari `errors-intro.go` (`sendSMSToCouple`):

```go
func sendSMSToCouple(messageToCustomer, messageToSpouse string) (float64, error) {
	customerCost, customerSendError := sendSingleSMS(messageToCustomer)
	if customerSendError != nil {
		return 0.0, customerSendError
	}

	spouseCost, spouseSendError := sendSingleSMS(messageToSpouse)
	if spouseSendError != nil {
		return 0, spouseSendError
	}

	return spouseCost + customerCost, nil
}
```

```mermaid
flowchart TD
    Call["Panggil sendSingleSMS(message)"] --> Check{"sendError != nil?"}
    Check -->|Ya| EarlyReturn["Tangani / return 0.0, sendError"]
    Check -->|Tidak| Next["Lanjutkan proses dengan hasil valid"]
    EarlyReturn --> Defer["Jalankan defer (cleanup / pemisah)"]
    Next --> Defer
```

> **Tip (`defer` + *early return*):** Pada `testSendSMSToCouple`, `testCustomDivideError`, dan `testErrorsPackageDivide`, pernyataan `defer fmt.Println("========")` diletakkan di awal fungsi. Tujuannya agar garis pemisah (atau proses *cleanup* seperti menutup file/koneksi) **selalu dieksekusi**, baik saat fungsi selesai normal maupun saat *return* lebih awal karena error.

## 2. Interface Bawaan `error`

Di Go, `error` bukanlah kata kunci khusus, melainkan *built-in interface* yang sangat sederhana:

```go
type error interface {
	Error() string
}
```

Karena implementasi interface di Go bersifat **implisit**, tipe data apa pun yang memiliki method `Error() string` secara otomatis memenuhi interface `error`. Ketika nilai bertipe `error` dikirim ke `fmt.Println(divisionError)`, package `fmt` otomatis memanggil method `Error()` untuk mencetak pesan kesalahannya.

## 3. Memformat String Error (`fmt.Sprintf` & `fmt.Errorf`)

Ketika pesan error perlu menyertakan data dinamis (seperti batas karakter, biaya, atau nomor penerima), Go menyediakan dua fungsi utama dari package `fmt`:

- **`fmt.Sprintf(...)`** — menghasilkan `string` terformat (berguna jika Anda membuat fungsi helper pembuat teks pesan error).
  Contoh dari `formatting-error-strings.go`:

  ```go
  func getSMSErrorString(cost float64, recipient string) string {
  	return fmt.Sprintf("SMS that costs $%.2f to be sent to '%v' can not be sent",
  		cost,
  		recipient,
  	)
  }
  ```

- **`fmt.Errorf(...)`** — langsung membentuk dan mengembalikan nilai bertipe **`error`** dengan pesan terformat.
  Contoh dari `errors-intro.go`:

  ```go
  if len(message) > maximumTextLength {
  	return 0.0, fmt.Errorf("can't send texts over %v characters", maximumTextLength)
  }
  ```

> **Catatan Go Modern (`%w`):** Saat ingin membungkus (*wrap*) error yang sudah ada dengan konteks tambahan tanpa menghilangkan error aslinya, gunakan verb `%w` di dalam `fmt.Errorf("gagal memproses SMS: %w", sendError)` agar tetap dapat diperiksa memakai `errors.Is` atau `errors.As`.

## 4. Membuat Custom Error Type

Jika pesan teks saja tidak cukup — misalnya Anda ingin menyimpan data terstruktur di dalam error (seperti angka pembilang, kode status, atau nama field) — buatlah **struct kustom** yang mengimplementasikan method `Error() string`.

Contoh dari `custom-errors.go`:

```go
type divideError struct {
	dividend float64
}

func (divisionError divideError) Error() string {
	return fmt.Sprintf("can not divide %v by zero", divisionError.dividend)
}

func divideWithCustomError(dividend, divisor float64) (float64, error) {
	if divisor == 0 {
		return 0, divideError{dividend: dividend}
	}

	return dividend / divisor, nil
}
```

Karena `divideError` memiliki method `Error() string`, instance `divideError{dividend: dividend}` dapat langsung dikembalikan sebagai tipe interface `error`.

## 5. Package Standar `errors` (`errors.New`)

Jika pesan error bersifat **statis** (tidak membutuhkan placeholder format dinamis), gunakan `errors.New` dari package standar `errors`. Ini lebih ringkas dan jelas dibandingkan `fmt.Errorf`.

Contoh dari `errors-package.go`:

```go
import "errors"

func divideWithErrorsPackage(dividend, divisor float64) (float64, error) {
	if divisor == 0 {
		return 0, errors.New("no dividing by 0")
	}

	return dividend / divisor, nil
}
```

### Kapan Memakai yang Mana?

| Cara Membuat Error | Kapan Digunakan | Contoh |
| --- | --- | --- |
| `errors.New("...")` | Pesan error statis tanpa interpolasi variabel. | `errors.New("no dividing by 0")` |
| `fmt.Errorf("...", ...)` | Pesan error dinamis yang menyertakan nilai variabel atau membungkus error lain (`%w`). | `fmt.Errorf("can't send texts over %v characters", maximumTextLength)` |
| *Custom error struct* | Membutuhkan data/konteks terstruktur di dalam error atau pembedaan tipe error secara programatik. | `divideError{dividend: dividend}` |

## 6. Best Practices & Jebakan Umum (Gotchas)

- **Jangan abaikan error dengan `_`:** Mengabaikan nilai error (`result, _ := doSomething()`) dapat menyembunyikan bug fatal di produksi. Selalu periksa atau tangani error secara sadar.
- **Konvensi penulisan pesan error di Go:** Mulai pesan error dengan **huruf kecil** dan **tanpa tanda baca di akhir** (contoh: `"no dividing by 0"`, bukan `"No dividing by 0."`), karena pesan error sering digabungkan dengan konteks lain saat di-log atau dibungkus.
- **Kembalikan *zero value* saat terjadi error:** Jika mengembalikan error non-`nil`, kembalikan *zero value* untuk nilai hasilnya (`return 0, divisionError`) agar pemanggil tidak tergoda memakai data parsial yang tidak valid.
- **Periksa error sebelum memakai hasil:** Jangan pernah memakai variabel hasil (`quotient`, `totalCost`) sebelum memastikan `if divisionError != nil` sudah ditangani.

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan penanganan error di folder `error-handling/`.
- `errors-intro.go` — dasar penanganan error dengan *multiple return values*, `fmt.Errorf`, pengecekan `if err != nil`, dan penggunaan `defer` (`runErrorsIntroExercise`).
- `formatting-error-strings.go` — membentuk string pesan kesalahan yang informatif dan rapi menggunakan `fmt.Sprintf` (`runFormattingErrorStringsExercise`).
- `custom-errors.go` — membuat *custom error type* berupa struct `divideError` yang mengimplementasikan interface `error` melalui method `Error() string` (`runCustomErrorsExercise`).
- `errors-package.go` — membuat error statis secara ringkas menggunakan `errors.New` dari package standar `errors` (`runErrorsPackageExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./error-handling
```
