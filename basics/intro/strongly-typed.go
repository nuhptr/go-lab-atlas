package main

import "fmt"

func runStronglyTypedExercise() {
	var username string = "Doris"
	var password string = "s3cr3t"

	fmt.Println("Authorization: Basic", username+":"+password)
}
