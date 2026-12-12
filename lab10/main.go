package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("1. Exercitiul 1 (Model epidemic SI - Push)")
		fmt.Println("2. Exercitiul 2 (Average Gossip - Push-Pull)")
		fmt.Println("0. Iesire")
		fmt.Print("Alege exercitiul dorit: ")

		if !input.Scan() {
			return
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			exercitiul1(input)
		case "2":
			exercitiul2(input)
		case "0":
			fmt.Println("Inchidere program.")
			return
		default:
			fmt.Println("Optiune invalida! Alege un numar din meniu.")
		}
	}
}
