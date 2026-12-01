package main
import "fmt"

type AlatMusik interface {
	Mainkan()
}

type Gitar struct {
	Merek string
}

type Drum struct {
	JumlahTabung int
}

func (g Gitar) Mainkan() {
	fmt.Println("Memainkan gitar merek", g.Merek)
}

func (d Drum) Mainkan() {
	fmt.Println("Memainkan drum dengan", d.JumlahTabung, "tabung.")
}

func TampilkanMusik(alat AlatMusik) {
	alat.Mainkan()
}

func main() {
	gitarListrik := Gitar{
		Merek: "Yamaha",
	}

	drumSet := Drum{
		JumlahTabung: 5,
	}

	TampilkanMusik(gitarListrik)
	TampilkanMusik(drumSet)
}