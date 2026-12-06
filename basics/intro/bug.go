package main

import "fmt"

/**
 * runBugExercise calculates and prints the total messaging cost for Doris's messages.
 */
func runBugExercise() {
	messagesFromDoris := []string{
		"You doing anything later??",
		"Did you get my last message?",
		"Don't leave me hanging...",
		"Please respond I'm lonely!",
	}

	messageCount := float64(len(messagesFromDoris))
	costPerMessage := 0.02
	totalCost := messageCount * costPerMessage

	fmt.Printf(
		"You have %v messages from Doris. At $%.2f per message, that comes to a total of $%.2f.\n",
		messageCount,
		costPerMessage,
		totalCost,
	)
}
