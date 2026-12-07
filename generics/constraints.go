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
func chargeForLineItem[LineItemType lineItem](newItem LineItemType, existingItems []LineItemType, balance float64) ([]LineItemType, float64, error) {
	// Memanggil GetCost() dijamin aman pada waktu kompilasi karena constraint lineItem.
	remainingBalance := balance - newItem.GetCost()

	if remainingBalance < 0 {
		return nil, 0, errors.New("insufficient funds")
	}

	updatedItems := append(existingItems, newItem)

	return updatedItems, remainingBalance, nil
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
func (plan subscriptionPlan) GetName() string {
	return fmt.Sprintf("%s subscription", plan.interval)
}

/**
 * GetCost menghitung biaya langganan berdasarkan interval bulanan atau tahunan.
 */
func (plan subscriptionPlan) GetCost() float64 {
	if plan.interval == "monthly" {
		return 25.00
	}

	if plan.interval == "yearly" {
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
func (usagePlan oneTimeUsagePlan) GetName() string {
	return fmt.Sprintf("one time usage plan with %v emails", usagePlan.numEmailsAllowed)
}

/**
 * GetCost menghitung total biaya paket sekali pakai dengan tarif 0.03 per email.
 */
func (usagePlan oneTimeUsagePlan) GetCost() float64 {
	const costPerEmail = 0.03

	return float64(usagePlan.numEmailsAllowed) * costPerEmail
}

/**
 * testChargeForLineItem menjalankan simulasi penagihan item generik dan menampilkan
 * sisa saldo atau pesan error ketika saldo tidak mencukupi.
 */
func testChargeForLineItem[LineItemType lineItem](newItem LineItemType, existingItems []LineItemType, balance float64) {
	fmt.Println(" --- ")
	fmt.Printf("Charging customer for a '%s', current balance is %v...\n", newItem.GetName(), balance)

	updatedItems, remainingBalance, chargeError := chargeForLineItem(newItem, existingItems, balance)
	if chargeError != nil {
		fmt.Printf("Got error: %v\n", chargeError)

		return
	}

	fmt.Printf("New balance is: %v. Total number of line items is now %v\n", remainingBalance, len(updatedItems))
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
