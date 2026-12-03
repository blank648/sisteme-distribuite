package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

type mesajLocalWrite struct {
	tip     string
	valoare int
	primar  int
	raspuns chan int
}

func nodLocalWrite(id int, canale []chan mesajLocalWrite, wg *sync.WaitGroup) {
	defer wg.Done()

	x := 0
	primar := 0
	for mesaj := range canale[id] {
		switch mesaj.tip {
		case "R":
			mesaj.raspuns <- x
		case "W":
			if id != primar {
				transfer := make(chan int)
				canale[primar] <- mesajLocalWrite{tip: "TRANSFER", raspuns: transfer}
				x = <-transfer
				primar = id

				confirmari := make(chan int)
				for i := range canale {
					if i != id {
						canale[i] <- mesajLocalWrite{tip: "PRIMAR", primar: id, raspuns: confirmari}
						<-confirmari
					}
				}
			}
			x = mesaj.valoare
			mesaj.raspuns <- x
		case "TRANSFER":
			mesaj.raspuns <- x
		case "PRIMAR":
			primar = mesaj.primar
			mesaj.raspuns <- 0
		case "SYNC":
			if id != primar {
				canale[primar] <- mesaj
				continue
			}
			confirmari := make(chan int)
			for i := range canale {
				if i != id {
					canale[i] <- mesajLocalWrite{tip: "UPDATE", valoare: x, raspuns: confirmari}
					<-confirmari
				}
			}
			mesaj.raspuns <- x
		case "UPDATE":
			x = mesaj.valoare
			mesaj.raspuns <- 0
		}
	}
}

func exercitiul2(input *bufio.Scanner) {
	fmt.Println("\nExercitiul 2: Local-write")
	fmt.Println("Introdu n si m, apoi cele m comenzi de forma R id, W id val sau SYNC:")

	if !input.Scan() {
		fmt.Println("Date de intrare incomplete.")
		return
	}
	initial := strings.Fields(input.Text())
	if len(initial) != 2 {
		fmt.Println("Date invalide: introdu n si m pe aceeasi linie.")
		return
	}
	n, errN := strconv.Atoi(initial[0])
	m, errM := strconv.Atoi(initial[1])
	if errN != nil || errM != nil || n < 1 || m < 0 {
		fmt.Println("Date invalide: n trebuie sa fie pozitiv, iar m nenegativ.")
		return
	}

	canale := make([]chan mesajLocalWrite, n)
	for i := range canale {
		canale[i] = make(chan mesajLocalWrite)
	}

	var wg sync.WaitGroup
	for i := range canale {
		wg.Add(1)
		go nodLocalWrite(i, canale, &wg)
	}
	defer func() {
		for _, canal := range canale {
			close(canal)
		}
		wg.Wait()
	}()

	for i := 0; i < m; i++ {
		if !input.Scan() {
			fmt.Println("Date de intrare incomplete.")
			return
		}
		campuri := strings.Fields(input.Text())
		if len(campuri) == 1 && campuri[0] == "SYNC" {
			raspuns := make(chan int)
			canale[0] <- mesajLocalWrite{tip: "SYNC", raspuns: raspuns}
			<-raspuns
			continue
		}
		if len(campuri) < 2 || (campuri[0] != "R" && campuri[0] != "W") ||
			(campuri[0] == "R" && len(campuri) != 2) ||
			(campuri[0] == "W" && len(campuri) != 3) {
			fmt.Println("Comanda invalida. Foloseste R id, W id val sau SYNC.")
			return
		}

		id, err := strconv.Atoi(campuri[1])
		if err != nil || id < 0 || id >= n {
			fmt.Println("ID de nod invalid.")
			return
		}

		mesaj := mesajLocalWrite{tip: campuri[0], raspuns: make(chan int)}
		if mesaj.tip == "W" {
			mesaj.valoare, err = strconv.Atoi(campuri[2])
			if err != nil {
				fmt.Println("Valoare invalida pentru scriere.")
				return
			}
		}

		canale[id] <- mesaj
		rezultat := <-mesaj.raspuns
		if mesaj.tip == "R" {
			fmt.Println(rezultat)
		}
	}
}
