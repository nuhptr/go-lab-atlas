# Modules & Tooling — Struktur Proyek dan Perkakas CLI Go

Ringkasan konsep pengembangan lokal di Go: cara kerja Go Modules (`go.mod`), perbedaan `package main` dan library package, aturan visibilitas *exported* vs *unexported*, pola *import* lokal dan *remote*, serta perintah CLI esensial Go.

## 1. Go Modules & File `go.mod`

Sejak Go 1.11 (dan menjadi standar penuh sejak Go 1.16), setiap proyek Go dikelola menggunakan **Go Modules**. Sebuah *module* adalah kumpulan *package* Go yang diberi versi secara bersamaan dan didefinisikan oleh file `go.mod` di direktori root proyek.

Contoh `go.mod` pada repositori ini:

```text
module github.com/nuhptr/go-lab-atlas

go 1.26.0
```

Komponen utama dalam manajemen module:

| File / Perintah | Fungsi |
| --- | --- |
| `go.mod` | Menyimpan *module path* (identitas unik proyek), versi minimum Go, dan daftar *dependency* eksternal (`require`). |
| `go.sum` | Menyimpan *cryptographic checksum* dari setiap versi *dependency* untuk menjamin build yang deterministik dan aman dari perubahan tak terduga. |
| `go mod init <module-path>` | Menginisialisasi module baru dan membuat file `go.mod`. |
| `go mod tidy` | Menambahkan *dependency* yang dipakai di kode namun belum tercatat di `go.mod`, serta menghapus *dependency* yang sudah tidak digunakan. |
| `go get <package>@<version>` | Mengunduh atau memperbarui versi *dependency* eksternal tertentu. |

> **Best Practice:** Selalu commit `go.mod` dan `go.sum` ke Git agar seluruh tim dan pipeline CI membangun aplikasi dengan versi *dependency* yang identik.

## 2. `package main` vs Library Package

Di Go, setiap file `.go` wajib dimulai dengan deklarasi `package <nama>`. Satu direktori hanya boleh memiliki **satu nama package** (pengecualiannya hanyalah file pengujian dengan akhiran `_test`, misalnya `package billing_test`).

| Aspek | `package main` (Executable) | Library Package (mis. `package billing`) |
| --- | --- | --- |
| **Tujuan** | Menghasilkan file *binary* yang bisa dijalankan langsung. | Menyediakan fungsi, tipe, dan konstanta yang dapat di-*import* oleh package lain. |
| **Fungsi `main()`** | **Wajib ada** sebagai *entrypoint* program. | Tidak memerlukan fungsi `main()`. |
| **Cara Menjalankan** | `go run .` atau `go build` → menghasilkan executable binary. | Tidak bisa dijalankan langsung; diuji via `go test` atau di-*import* oleh `package main`. |
| **Contoh di Repo Ini** | `modules-and-tooling/main.go` bersama `local-development-intro.go`. | Package internal seperti `internal/email` atau package standar seperti `fmt`, `time`. |

> **Catatan:** File `main.go` dan `local-development-intro.go` berada di folder yang sama dan sama-sama mendeklarasikan `package main`. Karena satu package, `main()` di `main.go` bisa langsung memanggil `runLocalDevelopmentIntroExercise()` tanpa perlu `import`.

## 3. Exported vs Unexported Identifiers

Go tidak memiliki keyword `public`, `private`, atau `protected`. Visibilitas suatu *identifier* (fungsi, tipe `struct`, *field*, *method*, variabel, dan konstanta) ditentukan sepenuhnya oleh **kapitalisasi huruf pertamanya**:

- **Exported (`PascalCase`)** — diawali **huruf kapital** (misalnya `PrintServerStatus`, `ServerConfig`, `Port`). Dapat diakses dari **package lain** yang meng-*import* package tersebut.
- **Unexported (`camelCase`)** — diawali **huruf kecil** (misalnya `printServerStatus`, `runLocalDevelopmentIntroExercise`). Hanya dapat diakses di dalam **package yang sama**.

```go
package server

// Exported: bisa diakses dari package lain.
type ServerConfig struct {
	Host       string // Exported field
	Port       int    // Exported field
	secretKey  string // Unexported field: hanya bisa diakses di dalam package server
}

// Exported function.
func StartServer(configuration ServerConfig) {
	logStartup(configuration.Host, configuration.Port)
}

// Unexported helper function.
func logStartup(host string, port int) {
	// ...
}
```

> **Gotcha Umum:** Field `struct` yang *unexported* (huruf kecil) **diabaikan** oleh package encoding standar seperti `encoding/json`. Jika sebuah struct perlu di-marshal ke JSON, pastikan field-nya menggunakan `PascalCase`.

## 4. Local vs Remote Imports

Semua *import* di Go menggunakan jalur eksplisit tanpa relative path (`./` atau `../` tidak disarankan dan ditolak pada mode module):

```go
import (
	// 1. Standard Library (bawaan Go, tanpa domain)
	"fmt"
	"net/http"

	// 2. Local Package (berada di dalam module yang sama, diawali module path di go.mod)
	"github.com/nuhptr/go-lab-atlas/internal/mailer"

	// 3. Remote / Third-Party Package (diunduh otomatis ke module cache lewat go.mod)
	"github.com/google/uuid"
)
```

| Kategori Import | Pola Path | Sumber Kode |
| --- | --- | --- |
| **Standard Library** | `"fmt"`, `"sync"`, `"time"` | Bawaan instalasi Go (`GOROOT`). |
| **Local Package** | `"<module-path>/<subpackage>"` | Direktori lokal di dalam proyek yang sama. |
| **Remote Package** | `"github.com/<org>/<repo>/..."` | Diunduh dari Go Module Proxy (`proxy.golang.org`) dan dicatat di `go.mod`. |

> **Tip:** Jika sebuah package lokal tidak ingin bisa di-*import* oleh proyek eksternal di luar module Anda, letakkan di dalam folder bernama `internal/` — compiler Go secara otomatis menegakkan batasan akses tersebut.

## 5. Perkakas CLI Esensial Go

Salah satu keunggulan utama Go adalah ekosistem *tooling* bawaan yang lengkap dan seragam tanpa perlu konfigurasi pihak ketiga:

| Perintah | Fungsi Utama | Contoh Penggunaan |
| --- | --- | --- |
| `go run` | Mengompilasi ke direktori sementara dan langsung menjalankan program (cocok untuk iterasi pengembangan cepat). | `go run ./modules-and-tooling` |
| `go build` | Mengompilasi source code menjadi *executable binary* mandiri di direktori kerja (atau lokasi `-o`). | `go build -o bin/mailio ./modules-and-tooling` |
| `go test` | Menjalankan seluruh unit test pada file `*_test.go`. Mendukung flag `-v` (verbose), `-cover`, dan `-race`. | `go test ./...` |
| `go vet` | Melakukan *static analysis* untuk menangkap bug umum yang lolos dari compiler (mis. format verb `fmt.Printf` salah, salinan `sync.Mutex`, unreachable code). | `go vet ./...` |
| `gofmt` | Memformat source code Go secara otomatis sesuai gaya standar resmi Go (indentasi tab, spasi, perataan struct). | `gofmt -w .` |
| `go install` | Mengompilasi dan memasang binary ke `$GOPATH/bin` (atau `$GOBIN`) agar bisa dipanggil langsung dari terminal mana saja. | `go install ./modules-and-tooling` |

### Alur Kerja Pengembangan Lokal yang Direkomendasikan

```mermaid
flowchart LR
    Edit["Tulis / Edit Kode (.go)"] --> Format["gofmt -w ."]
    Format --> Vet["go vet ./..."]
    Vet --> Test["go test -race ./..."]
    Test --> Run["go run ./<folder> atau go build"]
```

### Gotcha & Best Practices Tooling

1. **Jangan jalankan `go run main.go` jika package terdiri dari banyak file:** Menyebutkan satu file saja (`go run main.go`) membuat Go hanya mengompilasi file tersebut sehingga fungsi di file lain dalam package yang sama (seperti `runLocalDevelopmentIntroExercise` di `local-development-intro.go`) tidak ditemukan (`undefined`). Selalu jalankan dengan path direktori package: `go run ./modules-and-tooling` atau `go run .`.
2. **Gunakan `./...` untuk cakupan rekursif:** Perintah seperti `go vet ./...` dan `go test ./...` akan memeriksa seluruh sub-package di dalam module sekaligus.
3. **Cross-compilation instan dengan `GOOS` dan `GOARCH`:** Anda bisa membangun binary Linux dari macOS cukup dengan `GOOS=linux GOARCH=amd64 go build ./modules-and-tooling`.

## Daftar Latihan di Folder Ini

- `main.go` — *entrypoint* tunggal untuk menjalankan latihan pengembangan lokal pada modul `modules-and-tooling`.
- `local-development-intro.go` — latihan dasar menjalankan program Go secara lokal melalui fungsi `printServerStatus` dan `runLocalDevelopmentIntroExercise` (simulasi siklus mulai dan henti server Mailio).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./modules-and-tooling
```
