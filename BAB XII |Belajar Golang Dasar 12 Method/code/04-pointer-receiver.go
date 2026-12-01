package main
import "fmt"

type Persediaan struct {
	NamaBarang string
	Jumlah     int
}

func (p *Persediaan) TambahStok(jumlah int) {
	p.Jumlah += jumlah
}

func main() {
	gudang := Persediaan{
		NamaBarang: "Keripik Pisang",
		Jumlah:     20,
	}

	fmt.Println("Barang:", gudang.NamaBarang)
	fmt.Println("Stok sebelum ditambah:", gudang.Jumlah)

	gudang.TambahStok(15)

	fmt.Println("Stok setelah ditambah:", gudang.Jumlah)
}