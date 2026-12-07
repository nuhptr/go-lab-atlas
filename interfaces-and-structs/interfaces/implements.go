package main

import (
	"fmt"
)

/**
 * employee mendefinisikan kontrak perilaku untuk seluruh jenis karyawan
 * yang memiliki nama dan perhitungan gaji tahunan.
 * Konsep Go: interface dengan beberapa method yang harus diimplementasikan seluruhnya.
 */
type employee interface {
	getName() string
	getSalary() int
}

/**
 * contractor merepresentasikan pekerja kontrak yang gajinya dihitung dari
 * tarif per jam dikalikan total jam kerja per tahun.
 * Konsep Go: implementasi implisit interface employee tanpa kata kunci implements.
 */
type contractor struct {
	name         string
	hourlyPay    int
	hoursPerYear int
}

/**
 * getName mengembalikan nama pekerja kontrak.
 * Konsep Go: method receiver untuk memenuhi kontrak pertama interface employee.
 */
func (pekerjaKontrak contractor) getName() string {
	return pekerjaKontrak.name
}

/**
 * getSalary menghitung total gaji tahunan pekerja kontrak berdasarkan tarif
 * per jam dan jumlah jam kerja per tahun.
 * Konsep Go: method receiver untuk memenuhi kontrak kedua interface employee.
 */
func (pekerjaKontrak contractor) getSalary() int {
	// Gaji tahunan kontraktor diperoleh dari perkalian tarif per jam dengan jam kerja setahun.
	return pekerjaKontrak.hourlyPay * pekerjaKontrak.hoursPerYear
}

/**
 * fullTimeEmployee merepresentasikan karyawan tetap dengan gaji tahunan tetap.
 * Konsep Go: tipe konkret lain yang memenuhi kontrak interface employee.
 */
type fullTimeEmployee struct {
	name   string
	salary int
}

/**
 * getSalary mengembalikan gaji tahunan tetap milik karyawan penuh waktu.
 * Konsep Go: implementasi method getSalary pada struct fullTimeEmployee.
 */
func (karyawanTetap fullTimeEmployee) getSalary() int {
	return karyawanTetap.salary
}

/**
 * getName mengembalikan nama karyawan penuh waktu.
 * Konsep Go: implementasi method getName pada struct fullTimeEmployee.
 */
func (karyawanTetap fullTimeEmployee) getName() string {
	return karyawanTetap.name
}

/**
 * testEmployee mencetak nama dan gaji tahunan dari setiap tipe yang memenuhi
 * interface employee.
 * Konsep Go: konsumsi interface untuk memperlakukan berbagai tipe karyawan secara seragam.
 */
func testEmployee(karyawan employee) {
	fmt.Println(karyawan.getName(), karyawan.getSalary())
	fmt.Println("====================================")
}

/**
 * runImplementsExercise menjalankan latihan implementasi interface pada
 * tipe karyawan penuh waktu dan pekerja kontrak.
 */
func runImplementsExercise() {
	testEmployee(fullTimeEmployee{
		name:   "Jack",
		salary: 50000,
	})
	testEmployee(contractor{
		name:         "Bob",
		hourlyPay:    100,
		hoursPerYear: 73,
	})
	testEmployee(contractor{
		name:         "Jill",
		hourlyPay:    872,
		hoursPerYear: 982,
	})
}
