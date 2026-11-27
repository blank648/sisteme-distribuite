package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

// Message reprezinta un mesaj transmis in una dintre cele doua runde.
type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	isByzantine bool
	inbox       chan Message
}

// byzFlood simuleaza fazele sincrone ale algoritmului Phase King.
func byzFlood(valori []int, s int) int {
	n := len(valori)
	noduri := make([]Node, n)
	for i, valoare := range valori {
		noduri[i] = Node{
			id:          i,
			x:           valoare,
			isByzantine: i < s,
			inbox:       make(chan Message, n),
		}
	}

	for faza := 0; faza < s+2; faza++ {
		// Fiecare nod trimite un vot fiecarui destinatar, inclusiv lui insusi.
		var wg sync.WaitGroup
		for i := range noduri {
			wg.Add(1)
			go func(nod *Node) {
				defer wg.Done()
				for j := range noduri {
					valoare := nod.x
					if nod.isByzantine {
						valoare = (nod.id + j + faza) % 2
					}
					noduri[j].inbox <- Message{SenderID: nod.id, Round: 1, Value: valoare}
				}
			}(&noduri[i])
		}
		wg.Wait()

		majoritati := make([]int, n)
		frecvente := make([]int, n)
		for i := range noduri {
			numarUnu := 0
			for j := 0; j < n; j++ {
				mesaj := <-noduri[i].inbox
				numarUnu += mesaj.Value
			}
			// Maj(U) este 0 la egalitate, conform definitiei din laborator.
			if numarUnu > n/2 {
				majoritati[i] = 1
				frecvente[i] = numarUnu
			} else {
				frecvente[i] = n - numarUnu
			}
		}

		// Cand n=1 si s=0, singurul nod conduce si a doua faza.
		lider := faza % n
		for i := range noduri {
			tie := majoritati[lider]
			if noduri[lider].isByzantine {
				tie = (lider + i + faza) % 2
			}
			noduri[i].inbox <- Message{SenderID: lider, Round: 2, Value: tie}
		}

		for i := range noduri {
			tie := <-noduri[i].inbox
			if frecvente[i] > n/2+s {
				noduri[i].x = majoritati[i]
			} else {
				noduri[i].x = tie.Value
			}
		}
	}

	// Primele s noduri sunt bizantine, deci nodul s este corect.
	return noduri[s].x
}

func main() {
	input := bufio.NewReader(os.Stdin)
	var n, s int
	if _, err := fmt.Fscan(input, &n, &s); err != nil || n < 1 || s < 0 || s > (n-1)/4 {
		fmt.Fprintln(os.Stderr, "Date invalide: sunt necesare n > 4s si s >= 0.")
		os.Exit(1)
	}

	valori := make([]int, n)
	for i := range valori {
		if _, err := fmt.Fscan(input, &valori[i]); err != nil || (valori[i] != 0 && valori[i] != 1) {
			fmt.Fprintln(os.Stderr, "Date invalide: sunt necesare n valori binare.")
			os.Exit(1)
		}
	}

	fmt.Println(byzFlood(valori, s))
}
