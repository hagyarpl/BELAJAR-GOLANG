package main
import "fmt"

func main(){
	angka := new(int)
	*angka = 75

	fmt.Println("Nilai:", *angka)
}