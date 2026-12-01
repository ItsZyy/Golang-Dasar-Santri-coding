package main
import "fmt"

type BisaTerbang interface {
	Terbang()
}

type Burung struct {
	Jenis string
}

type Pesawat struct {
	Model string
}

func (b Burung) Terbang() {
	fmt.Println(b.Jenis, "terbang menggunakan sayap.")
}

func (p Pesawat) Terbang() {
	fmt.Println("Pesawat", p.Model, "terbang menggunakan mesin.")
}

func main() {
	elang := Burung{
		Jenis: "Elang",
	}

	jet := Pesawat{
		Model: "Boeing 737",
	}

	var objek1 BisaTerbang = elang
	var objek2 BisaTerbang = jet

	objek1.Terbang()
	objek2.Terbang()
}