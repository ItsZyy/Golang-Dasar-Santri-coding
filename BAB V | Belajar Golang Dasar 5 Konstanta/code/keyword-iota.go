package main
import "fmt"

func main() {
	const (
		A = iota
		B
		C
		D
		E
	)
	fmt.Println(A)
	fmt.Println(B)
	fmt.Println(C)
	fmt.Println(D)
	fmt.Println(E)
}