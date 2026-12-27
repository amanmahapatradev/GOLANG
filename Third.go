package main

import "fmt"

func Third() {
	var username string = "wagslane"
	var password string = "2465431468"
	
	fmt.Println("Autherization: Basic", username+":"+password)
}