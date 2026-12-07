package main

import "fmt"

/**
 * biller adalah interface generik dengan parametric constraint CustomerType yang dibatasi
 * oleh interface customer. Setiap implementasi biller menagih tipe pelanggan spesifiknya.
 */
type biller[CustomerType customer] interface {
	Charge(CustomerType) billingRecord
	Name() string
}

/**
 * userBiller menangani penagihan untuk pelanggan individu berdasarkan tingkat paket (basic atau pro).
 */
type userBiller struct {
	Plan string
}

/**
 * Charge membuat tagihan untuk pelanggan individu dengan tarif 50.0 untuk paket standar
 * dan 100.0 untuk paket pro.
 */
func (billerInstance userBiller) Charge(targetUser individualUser) billingRecord {
	amount := 50.0

	if billerInstance.Plan == "pro" {
		amount = 100.0
	}

	return billingRecord{
		Customer: targetUser,
		Amount:   amount,
	}
}

/**
 * Name mengembalikan identitas nama biller pengguna beserta paketnya.
 */
func (billerInstance userBiller) Name() string {
	return fmt.Sprintf("%s user biller", billerInstance.Plan)
}

/**
 * organizationBiller menangani penagihan untuk pelanggan organisasi berdasarkan tingkat paketnya.
 */
type organizationBiller struct {
	Plan string
}

/**
 * Name mengembalikan identitas nama biller organisasi beserta paketnya.
 */
func (billerInstance organizationBiller) Name() string {
	return fmt.Sprintf("%s org biller", billerInstance.Plan)
}

/**
 * Charge membuat tagihan untuk organisasi dengan tarif 2000.0 untuk paket standar
 * dan 3000.0 untuk paket pro.
 */
func (billerInstance organizationBiller) Charge(targetOrganization organization) billingRecord {
	amount := 2000.0

	if billerInstance.Plan == "pro" {
		amount = 3000.0
	}

	return billingRecord{
		Customer: targetOrganization,
		Amount:   amount,
	}
}

/**
 * customer adalah interface dasar yang mensyaratkan setiap entitas pelanggan memiliki
 * alamat email penagihan.
 */
type customer interface {
	GetBillingEmail() string
}

/**
 * billingRecord menyimpan hasil tagihan yang berisi referensi pelanggan dan nominal tagihan.
 */
type billingRecord struct {
	Customer customer
	Amount   float64
}

/**
 * individualUser merepresentasikan pelanggan perorangan yang mengimplementasikan interface customer.
 */
type individualUser struct {
	UserEmail string
}

/**
 * GetBillingEmail mengembalikan alamat email milik pengguna individu.
 */
func (targetUser individualUser) GetBillingEmail() string {
	return targetUser.UserEmail
}

/**
 * organization merepresentasikan pelanggan berbentuk organisasi dengan seorang admin
 * sebagai penerima email penagihan.
 */
type organization struct {
	Admin individualUser
	Name  string
}

/**
 * GetBillingEmail mendelegasikan pengambilan email penagihan kepada admin organisasi.
 */
func (targetOrganization organization) GetBillingEmail() string {
	return targetOrganization.Admin.GetBillingEmail()
}

/**
 * testBiller memverifikasi pembuatan tagihan menggunakan interface generik biller[CustomerType]
 * untuk tipe pelanggan spesifik secara type-safe.
 */
func testBiller[CustomerType customer](targetBiller biller[CustomerType], targetCustomer CustomerType) {
	fmt.Printf("Using '%s' to create a bill for '%s'\n", targetBiller.Name(), targetCustomer.GetBillingEmail())
	createdBill := targetBiller.Charge(targetCustomer)
	fmt.Printf("Bill created for %v dollars\n", createdBill.Amount)
	fmt.Println(" --- ")
}

/**
 * runParametricConstraintsExercise menjalankan simulasi penagihan untuk pelanggan individu
 * dan organisasi guna mendemonstrasikan parametric constraints pada interface generik Go.
 */
func runParametricConstraintsExercise() {
	testBiller[individualUser](
		userBiller{Plan: "basic"},
		individualUser{UserEmail: "joe@example.com"},
	)

	testBiller[individualUser](
		userBiller{Plan: "basic"},
		individualUser{UserEmail: "samuel.boggs@example.com"},
	)

	testBiller[individualUser](
		userBiller{Plan: "pro"},
		individualUser{UserEmail: "jade.row@example.com"},
	)

	testBiller[organization](
		organizationBiller{Plan: "basic"},
		organization{Admin: individualUser{UserEmail: "challis.rane@example.com"}},
	)

	testBiller[organization](
		organizationBiller{Plan: "pro"},
		organization{Admin: individualUser{UserEmail: "challis.rane@example.com"}},
	)
}
