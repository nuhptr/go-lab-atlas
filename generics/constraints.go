package main

import (
	"errors"
	"fmt"
	"time"
)

/**
 * chargeForLineItem mengurangi saldo pelanggan berdasarkan biaya item baru yang memenuhi
 * constraint interface lineItem, lalu menambahkan item tersebut ke daftar item yang sudah ada.
 */
func chargeForLineItem[LineItemType lineItem](itemBaru LineItemType, daftarItemSebelumnya []LineItemType, saldoSaatIni float64) ([]LineItemType, float64, error) {
	// Memanggil GetCost() dijamin aman pada waktu kompilasi karena constraint lineItem.
	sisaSaldo := saldoSaatIni - itemBaru.GetCost()

	if sisaSaldo < 0 {
		return nil, 0, errors.New("insufficient funds")
	}

	daftarItemTerbaru := append(daftarItemSebelumnya, itemBaru)

	return daftarItemTerbaru, sisaSaldo, nil
}

/**
 * lineItem adalah interface constraint yang mensyaratkan setiap tipe item tagihan
 * memiliki metode untuk menghitung biaya dan mengambil nama deskriptifnya.
 */
type lineItem interface {
	GetCost() float64
	GetName() string
}

/**
 * subscriptionPlan merepresentasikan paket langganan berkala (bulanan atau tahunan)
 * yang mengimplementasikan interface lineItem.
 */
type subscriptionPlan struct {
	userEmail string
	startDate time.Time
	interval  string
}

/**
 * GetName mengembalikan nama deskriptif paket langganan berdasarkan intervalnya.
 */
func (paketLangganan subscriptionPlan) GetName() string {
	return fmt.Sprintf("%s subscription", paketLangganan.interval)
}

/**
 * GetCost menghitung biaya langganan berdasarkan interval bulanan atau tahunan.
 */
func (paketLangganan subscriptionPlan) GetCost() float64 {
	if paketLangganan.interval == "monthly" {
		return 25.00
	}

	if paketLangganan.interval == "yearly" {
		return 250.00
	}

	return 0.0
}

/**
 * oneTimeUsagePlan merepresentasikan paket kuota email sekali bayar
 * yang mengimplementasikan interface lineItem.
 */
type oneTimeUsagePlan struct {
	userEmail        string
	numEmailsAllowed int
}

/**
 * GetName mengembalikan nama paket kuota sekali pakai beserta jumlah kuota emailnya.
 */
func (paketKuota oneTimeUsagePlan) GetName() string {
	return fmt.Sprintf("one time usage plan with %v emails", paketKuota.numEmailsAllowed)
}

/**
 * GetCost menghitung total biaya paket sekali pakai dengan tarif 0.03 per email.
 */
func (paketKuota oneTimeUsagePlan) GetCost() float64 {
	const biayaPerEmail = 0.03

	return float64(paketKuota.numEmailsAllowed) * biayaPerEmail
}

/**
 * testChargeForLineItem menjalankan simulasi penagihan item generik dan menampilkan
 * sisa saldo atau pesan error ketika saldo tidak mencukupi.
 */
func testChargeForLineItem[LineItemType lineItem](itemBaru LineItemType, daftarItemSebelumnya []LineItemType, saldoSaatIni float64) {
	fmt.Println(" --- ")
	fmt.Printf("Charging customer for a '%s', current balance is %v...\n", itemBaru.GetName(), saldoSaatIni)

	daftarItemTerbaru, sisaSaldo, galatPenagihan := chargeForLineItem(itemBaru, daftarItemSebelumnya, saldoSaatIni)
	if galatPenagihan != nil {
		fmt.Printf("Got error: %v\n", galatPenagihan)

		return
	}

	fmt.Printf("New balance is: %v. Total number of line items is now %v\n", sisaSaldo, len(daftarItemTerbaru))
}

/**
 * runConstraintsExercise menjalankan berbagai skenario penagihan untuk subscriptionPlan
 * dan oneTimeUsagePlan menggunakan fungsi generik dengan interface constraint.
 */
func runConstraintsExercise() {
	testChargeForLineItem(
		subscriptionPlan{
			userEmail: "john@example.com",
			startDate: time.Now().UTC(),
			interval:  "yearly",
		},
		[]subscriptionPlan{},
		1000.00,
	)

	testChargeForLineItem(
		subscriptionPlan{
			userEmail: "jane@example.com",
			startDate: time.Now().UTC(),
			interval:  "monthly",
		},
		[]subscriptionPlan{
			{
				userEmail: "jane@example.com",
				startDate: time.Now().UTC().Add(-time.Hour * 24 * 7),
				interval:  "monthly",
			},
			{
				userEmail: "jane@example.com",
				startDate: time.Now().UTC().Add(-time.Hour * 24 * 7 * 52 * 2),
				interval:  "yearly",
			},
		},
		686.20,
	)

	testChargeForLineItem(
		oneTimeUsagePlan{
			userEmail:        "dillon@example.com",
			numEmailsAllowed: 5000,
		},
		[]oneTimeUsagePlan{},
		756.20,
	)

	testChargeForLineItem(
		oneTimeUsagePlan{
			userEmail:        "dalton@example.com",
			numEmailsAllowed: 100000,
		},
		[]oneTimeUsagePlan{
			{
				userEmail:        "dalton@example.com",
				numEmailsAllowed: 34200,
			},
		},
		32.20,
	)
}
