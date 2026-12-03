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
		fmt.Println("1. Exercitiul 1 (Remote-write blocant)")
		fmt.Println("2. Exercitiul 2 (Local-write)")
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
