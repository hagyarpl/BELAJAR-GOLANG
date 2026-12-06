package main
import "fmt"

func hitung(a, b int) (int, int) {
    return a + b, a * b
}

func main() {
    jumlah, kali := hitung(120, 12)

    fmt.Println("Jumlah:", jumlah)
    fmt.Println("Perkalian:", kali)
}