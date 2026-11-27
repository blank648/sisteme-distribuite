package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Message reprezinta o cerere a clientului sau o actualizare de la primar.
type Message struct {
	Tip        string
	Valoare    int
	Raspuns    chan int
	Confirmari chan struct{}
}

func nodRemoteWrite(id int, canale []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()

	x := 0
	for mesaj := range canale[id] {
		switch mesaj.Tip {
		case "R":
			mesaj.Raspuns <- x
		case "W":
			if id != 0 {
				canale[0] <- mesaj
				continue
			}

			x = mesaj.Valoare
			confirmari := make(chan struct{})
			for i := 1; i < len(canale); i++ {
				canale[i] <- Message{Tip: "UPDATE", Valoare: x, Confirmari: confirmari}
			}
			for i := 1; i < len(canale); i++ {
				<-confirmari
			}
			mesaj.Raspuns <- x
		case "UPDATE":
			x = mesaj.Valoare
			mesaj.Confirmari <- struct{}{}
		}
	}
}

func exercitiul1(input *bufio.Scanner) {
	fmt.Println("\nExercitiul 1: Remote-write (varianta blocanta)")
	fmt.Println("Introdu n si m, apoi cele m operatii de forma R id sau W id val:")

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

	canale := make([]chan Message, n)
	for i := range canale {
		canale[i] = make(chan Message)
	}

	var wg sync.WaitGroup
	for i := range canale {
		wg.Add(1)
		go nodRemoteWrite(i, canale, &wg)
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
		if len(campuri) < 2 || (campuri[0] != "R" && campuri[0] != "W") ||
			(campuri[0] == "R" && len(campuri) != 2) ||
			(campuri[0] == "W" && len(campuri) != 3) {
			fmt.Println("Operatie invalida. Foloseste R id sau W id val.")
			return
		}

		id, err := strconv.Atoi(campuri[1])
		if err != nil || id < 0 || id >= n {
			fmt.Println("ID de nod invalid.")
			return
		}

		mesaj := Message{Tip: campuri[0], Raspuns: make(chan int)}
		if mesaj.Tip == "W" {
			mesaj.Valoare, err = strconv.Atoi(campuri[2])
			if err != nil {
				fmt.Println("Valoare invalida pentru scriere.")
				return
			}
		}

		canale[id] <- mesaj
		rezultat := <-mesaj.Raspuns
		if mesaj.Tip == "R" {
			fmt.Println(rezultat)
		}
	}
}
