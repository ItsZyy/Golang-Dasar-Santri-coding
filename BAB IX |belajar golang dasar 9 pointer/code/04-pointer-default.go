package main
import "fmt"

func main(){
	angka := new(int)
	*angka = 50

	fmt.Println("Nilai:", *angka)
}