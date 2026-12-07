package main

import "fmt"

/**
 * getNameCounts mengelompokkan dan menghitung frekuensi nama berdasarkan
 * huruf awal (rune) di level luar dan nama lengkap di level dalam.
 * Konsep Go: nested map (map[rune]map[string]int) dan inisialisasi inner map.
 */
func getNameCounts(daftarNama []string) map[rune]map[string]int {
	petaJumlahNama := make(map[rune]map[string]int)

	for _, nama := range daftarNama {
		hurufAwal := rune(0)

		if len(nama) != 0 {
			hurufAwal = rune(nama[0])
		}

		// Inner map wajib diinisialisasi terlebih dahulu sebelum kunci di dalamnya ditulis.
		if _, tersedia := petaJumlahNama[hurufAwal]; !tersedia {
			petaJumlahNama[hurufAwal] = make(map[string]int)
		}

		if _, tersedia := petaJumlahNama[hurufAwal][nama]; !tersedia {
			petaJumlahNama[hurufAwal][nama] = 0
		}

		petaJumlahNama[hurufAwal][nama]++
	}

	return petaJumlahNama
}

/**
 * testNameCounts menghitung frekuensi nama dari daftar sampel dan mencetak
 * jumlah kemunculan untuk pasangan huruf awal dan nama target tertentu.
 */
func testNameCounts(daftarNama []string, hurufAwal rune, namaTarget string) {
	fmt.Printf("Generating counts for %v names...\n", len(daftarNama))

	petaJumlahNama := getNameCounts(daftarNama)
	jumlahKemunculan := petaJumlahNama[hurufAwal][namaTarget]
	fmt.Printf("Count for [%c][%s]: %d\n", hurufAwal, namaTarget, jumlahKemunculan)
	fmt.Println("=====================================")
}

/**
 * runNestedMapsExercise menjalankan serangkaian pengujian nested map
 * dengan ukuran sampel daftar nama yang semakin besar.
 */
func runNestedMapsExercise() {
	testNameCounts(getSampleNames(50), 'M', "Matthew")
	testNameCounts(getSampleNames(100), 'G', "George")
	testNameCounts(getSampleNames(150), 'D', "Drew")
	testNameCounts(getSampleNames(200), 'P', "Philip")
	testNameCounts(getSampleNames(250), 'B', "Bryant")
	testNameCounts(getSampleNames(300), 'M', "Matthew")
}

/**
 * getSampleNames mengembalikan potongan slice nama sampel sejumlah panjangPotongan
 * sebagai dataset pengujian untuk latihan nested map.
 */
func getSampleNames(panjangPotongan int) []string {
	daftarNama := []string{
		"Grant", "Eduardo", "Peter", "Matthew", "Matthew", "Matthew", "Peter", "Peter", "Henry", "Parker", "Parker", "Parker", "Collin", "Hayden", "George", "Bradley", "Mitchell", "Devon", "Ricardo", "Shawn", "Taylor", "Nicolas", "Gregory", "Francisco", "Liam", "Kaleb", "Preston", "Erik", "Alexis", "Owen", "Omar", "Diego", "Dustin", "Corey", "Fernando", "Clayton", "Carter", "Ivan", "Jaden", "Javier", "Alec", "Johnathan", "Scott", "Manuel", "Cristian", "Alan", "Raymond", "Brett", "Max", "Drew", "Andres", "Gage", "Mario", "Dawson", "Dillon", "Cesar", "Wesley", "Levi", "Jakob", "Chandler", "Martin", "Malik", "Edgar", "Sergio", "Trenton", "Josiah", "Nolan", "Marco", "Drew", "Peyton", "Harrison", "Drew", "Hector", "Micah", "Roberto", "Drew", "Brady", "Erick", "Conner", "Jonah", "Casey", "Jayden", "Edwin", "Emmanuel", "Andre", "Phillip", "Brayden", "Landon", "Giovanni", "Bailey", "Ronald", "Braden", "Damian", "Donovan", "Ruben", "Frank", "Gerardo", "Pedro", "Andy", "Chance", "Abraham", "Calvin", "Trey", "Cade", "Donald", "Derrick", "Payton", "Darius", "Enrique", "Keith", "Raul", "Jaylen", "Troy", "Jonathon", "Cory", "Marc", "Eli", "Skyler", "Rafael", "Trent", "Griffin", "Colby", "Johnny", "Chad", "Armando", "Kobe", "Caden", "Marcos", "Cooper", "Elias", "Brenden", "Israel", "Avery", "Zane", "Zane", "Zane", "Zane", "Dante", "Josue", "Zackary", "Allen", "Philip", "Mathew", "Dennis", "Leonardo", "Ashton", "Philip", "Philip", "Philip", "Julio", "Miles", "Damien", "Ty", "Gustavo", "Drake", "Jaime", "Simon", "Jerry", "Curtis", "Kameron", "Lance", "Brock", "Bryson", "Alberto", "Dominick", "Jimmy", "Kaden", "Douglas", "Gary", "Brennan", "Zachery", "Randy", "Louis", "Larry", "Nickolas", "Albert", "Tony", "Fabian", "Keegan", "Saul", "Danny", "Tucker", "Myles", "Damon", "Arturo", "Corbin", "Deandre", "Ricky", "Kristopher", "Lane", "Pablo", "Darren", "Jarrett", "Zion", "Alfredo", "Micheal", "Angelo", "Carl", "Oliver", "Kyler", "Tommy", "Walter", "Dallas", "Jace", "Quinn", "Theodore", "Grayson", "Lorenzo", "Joe", "Arthur", "Bryant", "Roman", "Brent", "Russell", "Ramon", "Lawrence", "Moises", "Aiden", "Quentin", "Jay", "Tyrese", "Tristen", "Emanuel", "Salvador", "Terry", "Morgan", "Jeffery", "Esteban", "Tyson", "Braxton", "Branden", "Marvin", "Brody", "Craig", "Ismael", "Rodney", "Isiah", "Marshall", "Maurice", "Ernesto", "Emilio", "Brendon", "Kody", "Eddie", "Malachi", "Abel", "Keaton", "Jon", "Shaun", "Skylar", "Ezekiel", "Nikolas", "Santiago", "Kendall", "Axel", "Camden", "Trevon", "Bobby", "Conor", "Jamal", "Lukas", "Malcolm", "Zackery", "Jayson", "Javon", "Roger", "Reginald", "Zachariah", "Desmond", "Felix", "Johnathon", "Dean", "Quinton", "Ali", "Davis", "Gerald", "Rodrigo", "Demetrius", "Billy", "Rene", "Reece", "Kelvin", "Leo", "Justice", "Chris", "Guillermo", "Matthew", "Matthew", "Matthew", "Kevon", "Steve", "Frederick", "Clay", "Weston", "Dorian", "Hugo", "Roy", "Orlando", "Terrance", "Kai", "Khalil", "Khalil", "Khalil", "Graham", "Noel", "Willie", "Nathanael", "Terrell", "Tyrone",
	}

	// Membatasi panjang potongan agar tidak melebihi kapasitas slice daftarNama.
	if panjangPotongan > len(daftarNama) {
		panjangPotongan = len(daftarNama)
	}

	return daftarNama[:panjangPotongan]
}
