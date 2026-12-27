package main

import "fmt"

func first() {
	messagesFromDoris := []string{
		"You doing anything later?",
		"Did you get my last message ?",
		"Don't leave me haning...",
		"Please respond I' lonely!",
	}
	numMessage := float64(len(messagesFromDoris))
	constPreMessage := .02

	totalCost := constPreMessage * numMessage

	fmt.Printf("Doris spent %.2f on text messages today\n", totalCost);
}

