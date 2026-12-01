package main
import "fmt"

func ubah(x *int) {
    *x = 100
}

func main() {
    angka := 10
    ubah(&angka)

    fmt.Println("Nilai setelah diubah:", angka)
}