package main
import "fmt"

func main() {
	kuota := 10

	if kuota > 70 {
		fmt.Println("Kuota melebihi batas")
	} else if kuota == 70 {
		fmt.Println("Kuota sudah penuh")
	} else {
		fmt.Println("Kuota masih tersedia")
	}
}