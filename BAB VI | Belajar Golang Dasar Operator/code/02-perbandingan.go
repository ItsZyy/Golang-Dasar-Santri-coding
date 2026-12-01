package main
import "fmt"

func main() {
	x := 10
	y := 5

	// Perbandingan
	fmt.Println("Apakah x lebih besar dari y?", x > y)
	fmt.Println("Apakah x lebih kecil dari y?", x < y)
	fmt.Println("Apakah x sama dengan y?", x == y)
	fmt.Println("Apakah x tidak sama dengan y?", x != y)
	fmt.Println("Apakah x lebih besar atau sama dengan y?", x >= y)
	fmt.Println("Apakah x lebih kecil atau sama dengan y?", x <= y)
}