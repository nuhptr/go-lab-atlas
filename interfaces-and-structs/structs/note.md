# Interfaces & Structs — Structs di Go

Ringkasan konsep dasar mengenai `struct` di Go: cara mendefinisikan dan menginisialisasi struct, *nested structs*, *embedded structs* (*composition* vs. *inheritance*), serta pembuatan *method* dengan *value receiver*.

## 1. Pengenalan Struct: Definisi & Inisialisasi

`struct` adalah tipe data komposit di Go yang digunakan untuk mengelompokkan beberapa *field* dengan tipe data yang bisa berbeda-beda menjadi satu kesatuan logis (mirip *object* atau *record* pada bahasa lain).

Contoh deklarasi `struct` dari `structs-intro.go`:

```go
type basicMessageToSend struct {
	phoneNumber int
	message     string
}
```

### Cara Inisialisasi Struct

| Gaya Inisialisasi | Contoh | Kelebihan / Catatan |
| --- | --- | --- |
| **Named fields** *(direkomendasikan)* | `basicMessageToSend{phoneNumber: 148255510981, message: "Halo"}` | Eksplisit, mudah dibaca, dan aman meskipun urutan field berubah. |
| **Partial / Zero value** | `basicMessageToSend{phoneNumber: 148255510981}` | Field `message` yang tidak diisi otomatis bernilai *zero value* (`""`). |
| **Zero-value struct** | `var messagePayload basicMessageToSend` | Semua field otomatis mendapat *zero value* (`0` untuk `int`, `""` untuk `string`, `false` untuk `bool`). |
| **Positional fields** *(hindari)* | `basicMessageToSend{148255510981, "Halo"}` | Rapuh; akan rusak atau salah urutan jika struktur field ditambah/digeser. |

### Akses Field & *Pass by Value*

- Field pada struct diakses menggunakan *dot notation* (operator titik), misalnya `messagePayload.message` dan `messagePayload.phoneNumber`.
- Saat sebuah struct dilewatkan ke fungsi seperti `testBasicMessage(messagePayload basicMessageToSend)`, Go mengirimkannya secara ***pass by value*** (salinan utuh dari struct tersebut). Artinya, mengubah field di dalam fungsi tidak akan memengaruhi struct aslinya di pemanggil.

## 2. Nested Structs (Struct Bersarang)

*Nested struct* terjadi ketika sebuah struct memiliki field yang bertipe struct lain. Pola ini sangat cocok untuk memodelkan data hierarkis dan menggunakan ulang struktur data yang sama di beberapa tempat.

Pada `nested-structs.go`, struct `nestedMessageToSend` menggunakan kembali struct `nestedMessageUser` untuk field `sender` dan `recipient`:

```go
type nestedMessageUser struct {
	name   string
	number int
}

type nestedMessageToSend struct {
	message   string
	sender    nestedMessageUser
	recipient nestedMessageUser
}
```

Untuk mengakses field di dalam struct bersarang, gunakan *chained dot access*:

```go
if messagePayload.recipient.number == 0 {
	return false
}
if messagePayload.sender.name == "" {
	return false
}
```

> **Catatan:** Pada fungsi `canSendNestedMessage`, pengecekan `== 0` dan `== ""` memanfaatkan sifat *zero value* di Go. Jika salah satu field pada `sender` atau `recipient` tidak diisi saat inisialisasi literal, Go tidak membiarkannya `undefined`, melainkan langsung mengisinya dengan *zero value*.

## 3. Embedded Structs (Composition vs. Inheritance)

Go **tidak memiliki *class* maupun *inheritance*** seperti Java, C++, atau Python. Sebagai gantinya, Go menganut prinsip ***composition over inheritance*** melalui **embedded struct** (menanamkan struct lain langsung tanpa menuliskan nama field).

Contoh dari `embedded-structs.go`:

```go
type embeddedUser struct {
	name   string
	number int
}

type messageSender struct {
	rateLimit int
	embeddedUser
}
```

```mermaid
flowchart LR
    MessageSender["messageSender"] --> RateLimit["rateLimit: int"]
    MessageSender --> EmbeddedUser["embeddedUser (embedded)"]
    EmbeddedUser --> Name["name: string (promoted)"]
    EmbeddedUser --> Number["number: int (promoted)"]
```

### Promoted Fields

Karena `embeddedUser` ditanamkan secara langsung di dalam `messageSender`, seluruh field milik `embeddedUser` otomatis **dipromosikan (*promoted fields*)** ke level atas `messageSender`:

```go
// Dapat diakses langsung tanpa perantara nama struct embeddedUser:
fmt.Println("Sender name:", senderProfile.name)
fmt.Println("Sender number:", senderProfile.number)
fmt.Println("Sender rateLimit:", senderProfile.rateLimit)
```

### Perbandingan Nested Struct vs. Embedded Struct vs. OOP Inheritance

| Aspek | Nested Struct | Embedded Struct (Go) | Inheritance (OOP Klasik) |
| --- | --- | --- | --- |
| Deklarasi field | Punya nama field (`sender nestedMessageUser`) | Tanpa nama field (`embeddedUser`) | Kata kunci `extends` / subclassing |
| Cara akses field | Bertingkat (`payload.sender.name`) | Langsung via *promoted field* (`sender.name`) | Langsung (`this.name`) |
| Relasi konseptual | *Has-a* eksplisit | *Has-a* dengan akses ringkas (*composition*) | *Is-a* (hierarki parent-child) |
| Polimorfisme tipe | Tidak | Tidak otomatis menjadi tipe *parent* (pakai `interface` untuk polimorfisme) | Ya (subclass dianggap tipe parent) |

### Gotcha Penting pada Embedded Struct

1. **Inisialisasi struct literal tetap memakai nama tipe embedded-nya:**
   Meskipun `senderProfile.name` bisa diakses langsung, saat membuat struct literal Anda **tidak bisa** menulis `messageSender{name: "Deborah"}`. Anda tetap harus menuliskannya lewat nama tipe struct yang ditanamkan:

   ```go
   senderProfile := messageSender{
   	rateLimit: 10000,
   	embeddedUser: embeddedUser{
   		name:   "Deborah",
   		number: 18055558790,
   	},
   }
   ```

2. **Field Shadowing:**
   Jika struct luar dan struct yang ditanamkan memiliki field dengan nama yang sama, field milik struct luar yang akan diprioritaskan saat diakses langsung. Field milik struct dalam tetap bisa diakses secara eksplisit melalui nama tipenya (misalnya `senderProfile.embeddedUser.name`).

## 4. Methods pada Struct (Value Receiver)

Di Go, *method* adalah fungsi biasa yang memiliki argumen khusus bernama **receiver** yang diletakkan di antara kata kunci `func` dan nama method.

Contoh dari `methods.go`:

```go
type authenticationInfo struct {
	username string
	password string
}

func (authentication authenticationInfo) getBasicAuth() string {
	return "Authorization: Basic " + authentication.username + ":" + authentication.password
}
```

Cara pemanggilannya sama seperti method pada bahasa berorientasi objek:

```go
credentials := authenticationInfo{
	username: "Google",
	password: "12345",
}
fmt.Println(credentials.getBasicAuth())
```

### Karakteristik Value Receiver

- **Menerima salinan (*copy*):** `(authentication authenticationInfo)` adalah *value receiver*. Setiap kali method dipanggil, Go menyalin nilai struct `authenticationInfo`.
- **Aman untuk operasi baca (*read-only*):** Karena bekerja pada salinan, method dengan *value receiver* tidak dapat mengubah state struct aslinya.
- **Kapan butuh *pointer receiver*?** Jika sebuah method perlu memodifikasi field pada struct asli atau struct berukuran sangat besar sehingga penyalinan terasa mahal, gunakan *pointer receiver* (`*authenticationInfo`) — konsep ini dibahas lebih mendalam pada modul `pointers`.

## 5. Best Practices & Jebakan Umum (Gotchas)

- **Selalu gunakan *named fields*** saat membuat struct literal agar kode tahan terhadap perubahan definisi struct di masa depan.
- **Ingat *pass by value*:** Mengubah field struct di dalam fungsi biasa atau *value receiver* hanya mengubah salinannya, bukan variabel asli.
- **Manfaatkan *zero value* dengan sadar:** Desain struct agar *zero value*-nya bermakna atau mudah divalidasi dengan *guard clause* (seperti pada `canSendNestedMessage`).
- **Jangan keliru menyamakan embedding dengan inheritance:** `messageSender` yang menanamkan `embeddedUser` tetap bukan bertipe `embeddedUser`. Jika fungsi meminta parameter bertipe `embeddedUser`, Anda harus mengirimkan `senderProfile.embeddedUser`, bukan `senderProfile`.

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan struct di folder `interfaces-and-structs/structs/`.
- `structs-intro.go` — deklarasi struct dasar (`basicMessageToSend`), inisialisasi dengan *named fields*, dan *pass by value* ke fungsi (`runStructsIntroExercise`).
- `nested-structs.go` — penggunaan struct bersarang (`nestedMessageToSend` dan `nestedMessageUser`) beserta validasi *zero value* menggunakan *guard clause* (`runNestedStructsExercise`).
- `embedded-structs.go` — komposisi struct menggunakan *embedded struct* (`messageSender` menanamkan `embeddedUser`) dan akses *promoted fields* (`runEmbeddedStructsExercise`).
- `methods.go` — pembuatan dan pemanggilan *method* dengan *value receiver* (`getBasicAuth`) pada struct `authenticationInfo` (`runMethodsExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./interfaces-and-structs/structs
```
