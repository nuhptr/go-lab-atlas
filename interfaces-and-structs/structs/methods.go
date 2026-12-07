package main

import "fmt"

/**
 * authenticationInfo menyimpan kredensial username dan password untuk
 * kebutuhan pembentukan header autentikasi dasar (Basic Auth).
 * Konsep Go: struct sebagai tipe data yang dapat memiliki method.
 */
type authenticationInfo struct {
	username string
	password string
}

/**
 * getBasicAuth membentuk string header Authorization Basic dari username
 * dan password milik receiver authenticationInfo.
 * Konsep Go: method dengan value receiver pada struct.
 */
func (dataAutentikasi authenticationInfo) getBasicAuth() string {
	// Menggabungkan field milik receiver menjadi format header Basic Auth.
	return "Authorization: Basic " + dataAutentikasi.username + ":" + dataAutentikasi.password
}

/**
 * testAuthenticationInfo memanggil method getBasicAuth dan mencetak hasilnya.
 * Konsep Go: pemanggilan method pada instance struct.
 */
func testAuthenticationInfo(dataAutentikasi authenticationInfo) {
	fmt.Println(dataAutentikasi.getBasicAuth())
	fmt.Println("====================================")
}

/**
 * runMethodsExercise menjalankan latihan method pada struct dengan beberapa
 * contoh kredensial layanan.
 */
func runMethodsExercise() {
	testAuthenticationInfo(authenticationInfo{
		username: "Google",
		password: "12345",
	})
	testAuthenticationInfo(authenticationInfo{
		username: "Bing",
		password: "98765",
	})
	testAuthenticationInfo(authenticationInfo{
		username: "DDG",
		password: "76921",
	})
}
