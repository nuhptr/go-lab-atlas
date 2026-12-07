# Interfaces & Structs — Interfaces di Go

Ringkasan konsep `interface` di Go: implementasi implisit (*implicit satisfaction*), mengimplementasikan satu maupun banyak interface, *type assertion* yang aman vs. rawan *panic*, *type switch*, serta prinsip desain interface yang bersih.

## 1. Apa Itu Interface & Implementasi Implisit (*Implicit Satisfaction*)

`interface` di Go adalah kumpulan **method signatures** yang mendefinisikan kontrak perilaku (*behavior*), bukan kumpulan data.

Berbeda dengan Java atau TypeScript, Go **tidak memiliki kata kunci `implements`**. Sebuah tipe konkret dianggap memenuhi sebuah interface **secara implisit** (*structural typing* / *duck typing*) begitu tipe tersebut mengimplementasikan **seluruh** method yang tercantum pada interface.

Contoh dari `interfaces-intro.go`:

```go
type notificationMessage interface {
	getMessage() string
}

type birthdayMessage struct {
	birthdayTime  time.Time
	recipientName string
}

func (birthday birthdayMessage) getMessage() string {
	return fmt.Sprintf("Hi %s, it is your birthday on %s", birthday.recipientName, birthday.birthdayTime.Format(time.RFC3339))
}

type sendingReport struct {
	reportName    string
	numberOfSends int
}

func (report sendingReport) getMessage() string {
	return fmt.Sprintf(`Your "%s" report is ready. You've sent %v messages.`, report.reportName, report.numberOfSends)
}
```

Karena `birthdayMessage` dan `sendingReport` sama-sama memiliki method `getMessage() string`, keduanya otomatis dapat dikirimkan ke fungsi `sendNotificationMessage(notification notificationMessage)` — inilah bentuk **polimorfisme** di Go.

```mermaid
flowchart LR
    Birthday["birthdayMessage\ngetMessage() string"] -->|memenuhi implisit| Interface["notificationMessage\n(interface)"]
    Report["sendingReport\ngetMessage() string"] -->|memenuhi implisit| Interface
    Interface --> Consumer["sendNotificationMessage(notification)"]
```

### Wajib Memenuhi Seluruh Kontrak Method

Pada `implements.go`, interface `employee` memiliki dua method:

```go
type employee interface {
	getName() string
	getSalary() int
}
```

Baik `contractor` maupun `fullTimeEmployee` wajib mengimplementasikan **keduanya** (`getName()` dan `getSalary()`). Jika kurang satu method saja atau signature-nya berbeda (misalnya tipe return tidak sama), compiler Go langsung menolak saat kompilasi (*compile-time safety*).

## 2. Mengimplementasikan Banyak Interface (*Multiple Interfaces*)

Satu struct di Go tidak dibatasi hanya memenuhi satu interface. Selama struct tersebut memiliki seluruh method yang dibutuhkan, ia otomatis memenuhi **banyak interface sekaligus**.

Pada `multiple-interfaces.go`, struct `printableEmail` mengimplementasikan method `cost() float64` dan `print()`:

```go
type printableExpense interface {
	cost() float64
}

type messagePrinter interface {
	print()
}

type printableEmail struct {
	isSubscribed bool
	body         string
}
```

Hasilnya, satu instance `emailItem` bertipe `printableEmail` bisa dilewatkan ke dua parameter interface yang berbeda sekaligus:

```go
testMultipleInterfaces(emailItem, emailItem)
```

Pola ini mendukung **Interface Segregation Principle (ISP)**: setiap fungsi hanya bergantung pada kontrak terkecil yang benar-benar ia butuhkan (misalnya `printMessage` hanya menerima `messagePrinter`, tanpa peduli pada `cost()`).

## 3. Type Assertion: Aman (*Comma-Ok*) vs. Tidak Aman (*Panic*)

Saat kita memegang nilai bertipe `interface`, kita hanya bisa memanggil method yang ada di kontrak interface tersebut. Jika sewaktu-waktu perlu mengakses **field atau method spesifik** milik tipe konkret di baliknya, kita menggunakan **type assertion**.

Contoh dari `type-assertion.go` (`getAssertionExpenseReport`):

```go
func getAssertionExpenseReport(expenseItem assertionExpense) (string, float64) {
	emailExpense, isEmail := expenseItem.(assertionEmail)
	if isEmail {
		return emailExpense.toAddress, emailExpense.cost()
	}

	smsExpense, isSMS := expenseItem.(assertionSMS)
	if isSMS {
		return smsExpense.toPhoneNumber, smsExpense.cost()
	}

	return "", 0.0
}
```

### Perbandingan Bentuk Type Assertion

| Bentuk | Sintaks | Jika Tipe Cocok | Jika Tipe Tidak Cocok |
| --- | --- | --- | --- |
| **Aman (*comma-ok idiom*)** *(direkomendasikan)* | `emailExpense, isEmail := expenseItem.(assertionEmail)` | `emailExpense` berisi nilai konkret, `isEmail == true` | `emailExpense` berisi *zero value*, `isEmail == false` (**tidak panic**) |
| **Tidak aman (*single-value*)** | `emailExpense := expenseItem.(assertionEmail)` | `emailExpense` berisi nilai konkret | **Runtime `panic`!** Program langsung crash |

> **Gotcha:** Selalu gunakan pola *comma-ok* (`nilai, cocok := interfaceValue.(TipeKonkret)`) kecuali Anda 100% yakin tipe konkretnya tidak mungkin meleset. Pada `type-assertion.go`, tipe `assertionInvalidExpense{}` sengaja dimasukkan untuk menguji jalur *fallback* agar program tidak mengalami *panic*.

## 4. Type Switch (`switch nilai := interfaceValue.(type)`)

Ketika ada beberapa kemungkinan tipe konkret yang perlu ditangani, menulis *type assertion* berulang dengan `if` menjadi kurang ringkas. Go menyediakan **type switch** yang jauh lebih bersih dan idiomatis.

Contoh dari `type-switch.go` (`getSwitchExpenseReport`):

```go
func getSwitchExpenseReport(expenseItem switchExpense) (string, float64) {
	switch typedExpense := expenseItem.(type) {
	case switchEmail:
		return typedExpense.toAddress, typedExpense.cost()
	case switchSMS:
		return typedExpense.toPhoneNumber, typedExpense.cost()
	default:
		return "", 0.0
	}
}
```

- Di dalam setiap cabang `case`, variabel `typedExpense` otomatis memiliki tipe konkret sesuai cabang tersebut (`switchEmail` atau `switchSMS`), sehingga field spesifiknya langsung bisa diakses.
- Jika hanya ingin memeriksa jenis tipenya tanpa butuh mengakses field dari variabel pengikat, Anda boleh menulis `switch expenseItem.(type)` seperti yang terlihat pada `testTypeSwitch` dan `testTypeAssertion`.
- **Aturan sintaks:** Ekspresi `.(type)` **hanya boleh digunakan di dalam pernyataan `switch`**, tidak dapat digunakan pada assignment biasa.
- **Bonus konsep (`struct{}`):** Pada `type-assertion.go` dan `type-switch.go`, tipe `assertionInvalidExpense` dan `switchInvalidExpense` dideklarasikan sebagai *empty struct* (`struct{}`). *Empty struct* tidak memakan alokasi memori (`0 byte`) dan tetap bisa mengimplementasikan method interface.

## 5. Prinsip Desain Interface yang Bersih & Gotchas

1. **Buat interface sekecil mungkin (*Keep interfaces small*):**
   Pepatah terkenal di komunitas Go: *"The bigger the interface, the weaker the abstraction."* Interface terbaik biasanya hanya memiliki 1–3 method (contoh di standard library: `error`, `fmt.Stringer`, `io.Reader`, `io.Writer`).
2. **Definisikan interface di sisi pemakai (*consumer*), bukan produsen:**
   Karena implementasi bersifat implisit, package pemakai cukup mendefinisikan interface kecil sesuai method yang ia perlukan — kode jadi longgar (*decoupled*) dan mudah diuji (*mockable*).
3. **Interface bukan class:**
   Interface tidak menyimpan state/field dan tidak membentuk hierarki *inheritance*. Hindari memaksakan terlalu banyak *type assertion* jika sebenarnya perilaku tersebut lebih tepat dijadikan method pada interface.
4. **Waspadai *nil interface* vs. *typed nil*:**
   Sebuah variabel interface hanya bernilai `nil` jika **tipe konkret maupun nilainya** sama-sama `nil`. Interface yang menyimpan pointer `nil` dari suatu struct (`var report *sendingReport = nil`) akan membuat pengecekan `interfaceValue != nil` bernilai `true`.

## Daftar Latihan di Folder Ini

- `main.go` — entrypoint tunggal untuk menjalankan seluruh latihan interface di folder `interfaces-and-structs/interfaces/`.
- `interfaces-intro.go` — pengenalan deklarasi interface (`notificationMessage`) dan polimorfisme implisit pada `birthdayMessage` serta `sendingReport` (`runInterfacesIntroExercise`).
- `implements.go` — implementasi interface dengan beberapa method (`employee`) pada `contractor` dan `fullTimeEmployee` (`runImplementsExercise`).
- `multiple-interfaces.go` — satu struct (`printableEmail`) yang mengimplementasikan dua interface terpisah sekaligus (`printableExpense` dan `messagePrinter`) (`runMultipleInterfacesExercise`).
- `type-assertion.go` — mengekstrak tipe konkret dari interface `assertionExpense` secara aman menggunakan *comma-ok type assertion* (`runTypeAssertionExercise`).
- `type-switch.go` — membedakan beberapa tipe konkret (`switchEmail`, `switchSMS`, `switchInvalidExpense`) di balik interface `switchExpense` secara ringkas menggunakan *type switch* (`runTypeSwitchExercise`).

Jalankan dari root `go-lab-atlas`:

```bash
go run ./interfaces-and-structs/interfaces
```
