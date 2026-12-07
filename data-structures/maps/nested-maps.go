package main

import "fmt"

/**
 * getNameCounts mengelompokkan dan menghitung frekuensi nama berdasarkan
 * huruf awal (rune) di level luar dan nama lengkap di level dalam.
 * Konsep Go: nested map (map[rune]map[string]int) dan inisialisasi inner map.
 */
func getNameCounts(names []string) map[rune]map[string]int {
	nameCounts := make(map[rune]map[string]int)

	for _, name := range names {
		firstLetter := rune(0)

		if len(name) != 0 {
			firstLetter = rune(name[0])
		}

		// Inner map wajib diinisialisasi terlebih dahulu sebelum kunci di dalamnya ditulis.
		if _, exists := nameCounts[firstLetter]; !exists {
			nameCounts[firstLetter] = make(map[string]int)
		}

		if _, exists := nameCounts[firstLetter][name]; !exists {
			nameCounts[firstLetter][name] = 0
		}

		nameCounts[firstLetter][name]++
	}

	return nameCounts
}

/**
 * testNameCounts menghitung frekuensi nama dari daftar sampel dan mencetak
 * jumlah kemunculan untuk pasangan huruf awal dan nama target tertentu.
 */
func testNameCounts(names []string, initial rune, targetName string) {
	fmt.Printf("Generating counts for %v names...\n", len(names))

	nameCounts := getNameCounts(names)
	count := nameCounts[initial][targetName]
	fmt.Printf("Count for [%c][%s]: %d\n", initial, targetName, count)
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
 * getSampleNames mengembalikan potongan slice nama sampel sejumlah length
 * sebagai dataset pengujian untuk latihan nested map.
 */
func getSampleNames(length int) []string {
	names := []string{
		"Grant", "Eduardo", "Peter", "Matthew", "Matthew", "Matthew", "Peter", "Peter", "Henry", "Parker", "Parker", "Parker", "Collin", "Hayden", "George", "Bradley", "Mitchell", "Devon", "Ricardo", "Shawn", "Taylor", "Nicolas", "Gregory", "Francisco", "Liam", "Kaleb", "Preston", "Erik", "Alexis", "Owen", "Omar", "Diego", "Dustin", "Corey", "Fernando", "Clayton", "Carter", "Ivan", "Jaden", "Javier", "Alec", "Johnathan", "Scott", "Manuel", "Cristian", "Alan", "Raymond", "Brett", "Max", "Drew", "Andres", "Gage", "Mario", "Dawson", "Dillon", "Cesar", "Wesley", "Levi", "Jakob", "Chandler", "Martin", "Malik", "Edgar", "Sergio", "Trenton", "Josiah", "Nolan", "Marco", "Drew", "Peyton", "Harrison", "Drew", "Hector", "Micah", "Roberto", "Drew", "Brady", "Erick", "Conner", "Jonah", "Casey", "Jayden", "Edwin", "Emmanuel", "Andre", "Phillip", "Brayden", "Landon", "Giovanni", "Bailey", "Ronald", "Braden", "Damian", "Donovan", "Ruben", "Frank", "Gerardo", "Pedro", "Andy", "Chance", "Abraham", "Calvin", "Trey", "Cade", "Donald", "Derrick", "Payton", "Darius", "Enrique", "Keith", "Raul", "Jaylen", "Troy", "Jonathon", "Cory", "Marc", "Eli", "Skyler", "Rafael", "Trent", "Griffin", "Colby", "Johnny", "Chad", "Armando", "Kobe", "Caden", "Marcos", "Cooper", "Elias", "Brenden", "Israel", "Avery", "Zane", "Zane", "Zane", "Zane", "Dante", "Josue", "Zackary", "Allen", "Philip", "Mathew", "Dennis", "Leonardo", "Ashton", "Philip", "Philip", "Philip", "Julio", "Miles", "Damien", "Ty", "Gustavo", "Drake", "Jaime", "Simon", "Jerry", "Curtis", "Kameron", "Lance", "Brock", "Bryson", "Alberto", "Dominick", "Jimmy", "Kaden", "Douglas", "Gary", "Brennan", "Zachery", "Randy", "Louis", "Larry", "Nickolas", "Albert", "Tony", "Fabian", "Keegan", "Saul", "Danny", "Tucker", "Myles", "Damon", "Arturo", "Corbin", "Deandre", "Ricky", "Kristopher", "Lane", "Pablo", "Darren", "Jarrett", "Zion", "Alfredo", "Micheal", "Angelo", "Carl", "Oliver", "Kyler", "Tommy", "Walter", "Dallas", "Jace", "Quinn", "Theodore", "Grayson", "Lorenzo", "Joe", "Arthur", "Bryant", "Roman", "Brent", "Russell", "Ramon", "Lawrence", "Moises", "Aiden", "Quentin", "Jay", "Tyrese", "Tristen", "Emanuel", "Salvador", "Terry", "Morgan", "Jeffery", "Esteban", "Tyson", "Braxton", "Branden", "Marvin", "Brody", "Craig", "Ismael", "Rodney", "Isiah", "Marshall", "Maurice", "Ernesto", "Emilio", "Brendon", "Kody", "Eddie", "Malachi", "Abel", "Keaton", "Jon", "Shaun", "Skylar", "Ezekiel", "Nikolas", "Santiago", "Kendall", "Axel", "Camden", "Trevon", "Bobby", "Conor", "Jamal", "Lukas", "Malcolm", "Zackery", "Jayson", "Javon", "Roger", "Reginald", "Zachariah", "Desmond", "Felix", "Johnathon", "Dean", "Quinton", "Ali", "Davis", "Gerald", "Rodrigo", "Demetrius", "Billy", "Rene", "Reece", "Kelvin", "Leo", "Justice", "Chris", "Guillermo", "Matthew", "Matthew", "Matthew", "Kevon", "Steve", "Frederick", "Clay", "Weston", "Dorian", "Hugo", "Roy", "Orlando", "Terrance", "Kai", "Khalil", "Khalil", "Khalil", "Graham", "Noel", "Willie", "Nathanael", "Terrell", "Tyrone",
	}

	// Membatasi panjang potongan agar tidak melebihi kapasitas slice names.
	if length > len(names) {
		length = len(names)
	}

	return names[:length]
}
