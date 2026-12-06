# Basics — Why Go?

Ringkasan konsep dasar dari pengantar Go: kecepatan kompilasi, performa eksekusi, trade-off runtime, dan posisi Go di antara bahasa pemrograman lain.

## 1. Go Itu Cepat, Sederhana, dan Produktif

- Secara umum, bahasa **compiled** (seperti Go) berjalan jauh lebih cepat daripada bahasa **interpreted** (seperti JavaScript, Python, dan Ruby) pada sebagian besar benchmark.
- Walaupun kecepatan *eksekusi* Go sedikit di bawah **C** dan **Rust**, kecepatan **kompilasi** Go jauh lebih singkat — membuat feedback loop pengembangan sangat cepat dan produktif.

## 2. Perbandingan Kecepatan Go

| Kategori | Bahasa | Posisi Go |
| --- | --- | --- |
| Interpreted / VM-powered | Python, JavaScript, PHP, Ruby, Java | Go umumnya **lebih cepat dan lebih ringan** (memori lebih hemat, startup lebih singkat). |
| Low-level Compiled | C, C++, Rust | Eksekusi Go **sedikit lebih lambat** dibanding bahasa tanpa garbage collector. |

### Kenapa Eksekusi Go Sedikit di Bawah C / C++ / Rust?
Perbedaan kecil ini terutama berasal dari **Go runtime** yang menyediakan **automated memory management (garbage collection)**. Trade-off tersebut dipilih secara sadar demi mendapatkan:
- **Memory safety** (mengurangi bug memori manual seperti *use-after-free* atau *dangling pointer*).
- **Sintaks yang sederhana dan mudah dibaca**.

## 3. Sweet Spot: Produktivitas Manusia vs. Efisiensi Mesin

Jika dipetakan pada dua sumbu — **seberapa cepat/nyaman ditulis manusia** (*human ergonomics*) vs. **seberapa cepat/efisien dijalankan komputer** (*machine efficiency*):

- **Tinggi di manusia, rendah di mesin**: Ruby, Python, Perl, JavaScript.
- **Tinggi di mesin, berat ditulis manusia**: C, C++.
- **Tengah (VM)**: Java.
- **Sweet spot (kanan-atas)**: **Go** — memadukan kecepatan & efisiensi eksekusi tinggi dengan kesederhanaan sintaks yang tetap menyenangkan ditulis manusia.

Karena keseimbangan inilah Go sangat cocok untuk layanan backend dan pemrosesan data/teks bervolume besar secara aman dan sederhana.

## 4. Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan semua latihan di `basics/`.
- `learn-to-run-code.go` — latihan mencetak output pertama (`Hello, World!`).
- `bug.go` — latihan menghitung total biaya pengiriman pesan (`MessageCostSummary` / `runBugExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./basics
```
