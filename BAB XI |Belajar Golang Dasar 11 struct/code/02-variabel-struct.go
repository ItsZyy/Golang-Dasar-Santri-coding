package main
import "fmt"

type Latdastar struct {
	Nama       string
	Durasi     int
	Lokasi     string
	Peserta    int
}

func main() {
	var pelatihan Latdastar

	pelatihan.Nama = "Latihan Dasar Ketarunaan"
	pelatihan.Durasi = 90
	pelatihan.Lokasi = "Lapangan Utama"
	pelatihan.Peserta = 850

	fmt.Println("Informasi Latdastar")
	fmt.Println("Nama:", pelatihan.Nama)
	fmt.Println("Durasi:", pelatihan.Durasi, "hari")
	fmt.Println("Lokasi:", pelatihan.Lokasi)
	fmt.Println("Jumlah Peserta:", pelatihan.Peserta)
}
