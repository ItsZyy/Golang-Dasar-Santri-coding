package main
import "fmt"

func main() {
	angka := 10
	ptr := &angka

	fmt.Println("Nilai pointer:", *ptr)
}