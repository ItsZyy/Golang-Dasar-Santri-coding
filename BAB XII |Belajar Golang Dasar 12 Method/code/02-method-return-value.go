package main
import "fmt"

type Tanaman struct {
	Nama           string
	Tinggi         int
	Pertumbuhan    int
}

func (t Tanaman) TinggiSetelahSebulan() int {
	return t.Tinggi + t.Pertumbuhan
}

func main() {
	bunga := Tanaman{
		Nama:        "Matahari",
		Tinggi:      25,
		Pertumbuhan: 8,
	}

	hasil := bunga.TinggiSetelahSebulan()

	fmt.Println("Nama tanaman:", bunga.Nama)
	fmt.Println("Tinggi sekarang:", bunga.Tinggi, "cm")
	fmt.Println("Pertumbuhan per bulan:", bunga.Pertumbuhan, "cm")
	fmt.Println("Tinggi setelah sebulan:", hasil, "cm")
}