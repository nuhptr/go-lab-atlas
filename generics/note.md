# Generics — Type Parameters, Constraints, dan Parametric Constraints

Ringkasan lengkap mengenai **Generics** di Go (diperkenalkan sejak **Go 1.18**): alasan kehadirannya, sintaks *type parameter* `[T any]`, *type constraints* berbasis interface maupun *type set*, *parametric constraints* pada interface generik, serta panduan memilih antara Generics dan Interface biasa.

## 1. Mengapa Go Menambahkan Generics (Go 1.18+)?

Sebelum Go 1.18, jika kita ingin menulis fungsi utilitas sederhana seperti mengambil elemen terakhir dari sebuah slice, kita hanya punya dua pilihan yang sama-sama kurang ideal:

1. **Duplikasi kode untuk setiap tipe:** Menulis `getLastEmail([]emailItem)`, `getLastPayment([]paymentItem)`, `getLastString([]string)`, dst. — melanggar prinsip DRY dan merepotkan perawatan.
2. **Menggunakan `any` (`interface{}`):** Kehilangan *compile-time type safety* karena pemanggil harus melakukan *type assertion* manual yang rawan *runtime panic*.

Dengan **Generics**, kita cukup menulis satu fungsi atau tipe data yang bekerja untuk berbagai tipe sekaligus dengan **tetap mempertahankan keamanan tipe penuh pada waktu kompilasi** (*compile-time type safety*).

## 2. Type Parameters (`[ItemType any]`)

*Type parameter* ditulis di dalam tanda kurung siku `[...]` tepat setelah nama fungsi atau nama tipe, diikuti oleh **constraint**-nya.

Contoh dari `generics-intro.go`:

```go
func getLastItem[ItemType any](items []ItemType) ItemType {
	if len(items) == 0 {
		// Cara idiomatik mendapatkan zero value dari tipe generik.
		var zeroValue ItemType

		return zeroValue
	}

	return items[len(items)-1]
}
```

Hal penting yang perlu dipahami:

- **`any` adalah alias untuk `interface{}`:** Constraint `any` berarti *type parameter* menerima **tipe data apa pun** (`int`, `string`, `struct`, pointer, dll.). Namun, karena compiler tidak tahu operasi apa yang didukung tipe tersebut, kita hanya bisa melakukan operasi umum (seperti indeks slice, `len`, assignment, dan *zero value*).
- **Type Inference:** Saat memanggil `getLastItem(emailList)`, kita tidak wajib menulis `getLastItem[emailItem](emailList)` — compiler Go otomatis menyimpulkan `ItemType` dari tipe argumen yang diberikan.
- **Membuat Zero Value Generik:** Kita tidak bisa menulis `return nil` atau `return 0` untuk tipe generik `ItemType` karena `ItemType` belum tentu pointer atau angka. Deklarasi `var zeroValue ItemType` selalu aman menghasilkan *zero value* yang tepat untuk tipe apa pun.

## 3. Type Constraints (Interface & Type Sets)

Jika fungsi generik perlu memanggil *method* tertentu atau menggunakan operator (seperti `==`, `<`, `+`), constraint `any` tidak cukup. Kita harus mempersempit tipe yang diizinkan menggunakan **Type Constraint**.

### a. Built-in Constraint: `comparable`

`comparable` adalah constraint bawaan Go untuk semua tipe yang mendukung operator perbandingan `==` dan `!=` (cocok untuk pencarian elemen atau key `map`):

```go
func containsItem[ElementType comparable](items []ElementType, target ElementType) bool {
	for _, currentItem := range items {
		if currentItem == target {
			return true
		}
	}

	return false
}
```

### b. Custom Method Constraint (Interface Biasa)

Interface biasa di Go dapat langsung dipakai sebagai *type constraint*. Pada `constraints.go`, `chargeForLineItem` membatasi `LineItemType` agar wajib mengimplementasikan `lineItem`:

```go
type lineItem interface {
	GetCost() float64
	GetName() string
}

func chargeForLineItem[LineItemType lineItem](
	newItem LineItemType,
	existingItems []LineItemType,
	balance float64,
) ([]LineItemType, float64, error) {
	remainingBalance := balance - newItem.GetCost()
	if remainingBalance < 0 {
		return nil, 0, errors.New("insufficient funds")
	}

	return append(existingItems, newItem), remainingBalance, nil
}
```

**Keunggulan dibanding memakai parameter non-generik `[]lineItem`:**
- Di Go, `[]subscriptionPlan` **tidak bisa** langsung dikirim sebagai `[]lineItem`.
- Dengan generics `[LineItemType lineItem]`, kita bisa langsung mengirim `[]subscriptionPlan` dan mendapatkan kembali `[]subscriptionPlan` (bukan `[]lineItem`) tanpa konversi manual dan tanpa kehilangan tipe konkretnya!

### c. Union / Type Set Constraint (`|` dan `~`)

Interface constraint juga bisa mendefinisikan daftar tipe konkret menggunakan operator union `|` (serta prefix `~` agar mencakup *defined types* yang memiliki *underlying type* sama):

```go
type Numeric interface {
	~int | ~int64 | ~float64
}

func sumValues[NumberType Numeric](numbers []NumberType) NumberType {
	var total NumberType
	for _, number := range numbers {
		total += number
	}

	return total
}
```

> **Catatan:** Untuk constraint urutan seperti `<`, `<=`, `>`, `>=`, Go standard library menyediakan `cmp.Ordered` (di package `cmp` sejak Go 1.21).

## 4. Parametric Constraints (Interface dengan Type Parameter)

Interface itu sendiri juga dapat memiliki **type parameter**! Pola ini disebut *parametric constraint* dan sangat kuat ketika dua tipe harus saling cocok secara spesifik pada waktu kompilasi.

Contoh dari `parametric-constraints.go`:

```go
type customer interface {
	GetBillingEmail() string
}

// Interface generik: setiap biller terikat pada satu tipe pelanggan spesifik (CustomerType).
type biller[CustomerType customer] interface {
	Charge(CustomerType) billingRecord
	Name() string
}

func testBiller[CustomerType customer](targetBiller biller[CustomerType], targetCustomer CustomerType) {
	createdBill := targetBiller.Charge(targetCustomer)
	fmt.Printf("Bill created for %v dollars\n", createdBill.Amount)
}
```

Dengan desain ini:
- `userBiller` mengimplementasikan `biller[individualUser]` karena method-nya `Charge(individualUser) billingRecord`.
- `organizationBiller` mengimplementasikan `biller[organization]` karena method-nya `Charge(organization) billingRecord`.
- Jika seseorang tidak sengaja memanggil `testBiller[individualUser](organizationBiller{}, individualUser{})`, **compiler langsung menolak** sebelum kode sempat dijalankan — tidak mungkin lagi salah menagih `individualUser` menggunakan `organizationBiller`.

## 5. Kapan Menggunakan Generics vs Interface Biasa?

Generics bukan pengganti interface biasa. Gunakan panduan berikut agar kode Go tetap sederhana dan idiomatik:

| Situasi / Kebutuhan | Pilihan Terbaik | Alasan |
| --- | --- | --- |
| Koleksi heterogen dalam satu slice (mis. `[]lineItem` berisi campuran `subscriptionPlan` dan `oneTimeUsagePlan`). | **Interface biasa** | Generics mensyaratkan seluruh elemen slice bertipe seragam `[]LineItemType`. |
| Fungsi hanya memanggil *behavior* (method) tanpa perlu mempertahankan tipe konkret pada nilai kembalian (mis. `io.Reader`, `http.Handler`). | **Interface biasa** | Lebih sederhana, mudah dibaca, dan tidak menambah kompleksitas type parameter. |
| Struktur data atau fungsi utilitas umum untuk berbagai tipe (`Stack[T]`, `Set[T]`, `getLastItem[T]`, `slices.Contains`). | **Generics** | Menghilangkan duplikasi kode tanpa kehilangan *type safety*. |
| Menjaga konsistensi tipe antar-parameter atau antara input dan output (mis. `chargeForLineItem`, `biller[CustomerType]`). | **Generics + Constraints** | Compiler menjamin tipe input dan output cocok persis tanpa *type assertion*. |

### Gotcha Umum Generics di Go

- **Method tidak boleh memiliki type parameter baru sendiri:** Type parameter hanya bisa dideklarasikan pada fungsi bebas atau pada deklarasi tipe `struct`/`interface`, bukan pada method tambahan (`func (s MyStruct) Foo[T any]()` tidak valid di Go).
- **Jangan *over-abstract* terlalu dini:** Prinsip komunitas Go adalah *"write concrete code first, introduce generics when you actually see repetitive boilerplate across types."*

## Daftar Latihan di Folder Ini

- `main.go` — *entrypoint* tunggal untuk menjalankan seluruh latihan pada modul `generics`.
- `generics-intro.go` — pengenalan fungsi generik `[ItemType any]` dan penanganan *zero value* pada slice kosong (`getLastItem`, `emailItem`, `paymentItem`, `runGenericsIntroExercise`).
- `constraints.go` — penggunaan interface `lineItem` sebagai *type constraint* untuk memproses `subscriptionPlan` dan `oneTimeUsagePlan` secara *type-safe* (`chargeForLineItem`, `runConstraintsExercise`).
- `parametric-constraints.go` — penggunaan interface generik `biller[CustomerType customer]` agar `userBiller` dan `organizationBiller` hanya dapat menagih tipe pelanggan yang sesuai (`testBiller`, `runParametricConstraintsExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./generics
```
