package main
import "fmt"

type Kucing struct {
	Nama  string
	Warna string
	Umur  int
}

func (k Kucing) Perkenalan() {
	fmt.Printf("Halo, nama kucing ini %s.\n", k.Nama)
	fmt.Printf("Warnanya %s dan berumur %d tahun.\n", k.Warna, k.Umur)
}

func main() {
	hewan := Kucing{
		Nama:  "Mochi",
		Warna: "Oren",
		Umur:  2,
	}

	hewan.Perkenalan()
}