package main

import "fmt"

func main() {
	const status = "jomblo"

	switch status {
	case "punya pacar":
		fmt.Println("Selamat ya")
	case "jomblo":
		fmt.Println("When yaa....")
	default:
		fmt.Println("Status tidak diketahui")
	}
}
