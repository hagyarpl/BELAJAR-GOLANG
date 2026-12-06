package main
import "fmt"

func main() {
	hari := "Senin"

switch hari {
case "Senin":
    fmt.Println("Awal minggu")
case "Sabtu", "Minggu":
    fmt.Println("Weekend!")
default:
    fmt.Println("Hari biasa")
}

}