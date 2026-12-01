package main
import "fmt"

type Kendaraan struct {
	Merek string
	Warna string
}

func (k Kendaraan) UbahWarna(warnaBaru string) {
	k.Warna = warnaBaru

	fmt.Println("Warna di dalam method:", k.Warna)
}

func main() {
	mobil := Kendaraan{
		Merek: "Toyota",
		Warna: "Putih",
	}

	fmt.Println("Sebelum method dipanggil:", mobil.Warna)

	mobil.UbahWarna("Hitam")

	fmt.Println("Setelah method dipanggil:", mobil.Warna)
}