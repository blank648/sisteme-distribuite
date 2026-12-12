package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"
)

// NodeState reprezinta starea unui nod in modelul epidemic SI.
type NodeState int

const (
	StateS NodeState = iota
	StateI
)

// Message reprezinta mesajul de infectare transmis intre noduri prin canale.
type Message struct {
	From int
}

func drainInbox(ch <-chan Message) bool {
	received := false
	for {
		select {
		case <-ch:
			received = true
		default:
			return received
		}
	}
}

func nodSI(
	id int,
	initialState NodeState,
	neighbors []int,
	inbox []chan Message,
	pushTrigger <-chan struct{},
	pushDone chan<- int,
	commitTrigger <-chan struct{},
	commitDone chan<- bool,
	rng *rand.Rand,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	state := initialState
	for range pushTrigger {
		sent := 0
		if state == StateI && len(neighbors) > 0 {
			target := neighbors[rng.Intn(len(neighbors))]
			inbox[target] <- Message{From: id}
			sent = 1
		}
		pushDone <- sent

		if _, ok := <-commitTrigger; !ok {
			return
		}
		if drainInbox(inbox[id]) {
			state = StateI
		}
		commitDone <- (state == StateI)
	}
}

func esteGrafConexDinSursa(n int, adj [][]int, s int) bool {
	visited := make([]bool, n)
	queue := []int{s}
	visited[s] = true
	count := 1

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, nxt := range adj[curr] {
			if !visited[nxt] {
				visited[nxt] = true
				count++
				queue = append(queue, nxt)
			}
		}
	}
	return count == n
}

// simuleazaSI ruleaza simularea modelului SI Push cu gorutine si canale.
// Daca seed == 0, foloseste un seed bazat pe timpul curent.
func simuleazaSI(n int, edges [][2]int, s int, seed int64) (int, int, error) {
	if n < 1 {
		return 0, 0, fmt.Errorf("numarul de noduri trebuie sa fie cel putin 1")
	}
	if s < 0 || s >= n {
		return 0, 0, fmt.Errorf("nodul initial %d este invalid (interval valid: 0..%d)", s, n-1)
	}

	adj := make([][]int, n)
	for _, e := range edges {
		u, v := e[0], e[1]
		if u < 0 || u >= n || v < 0 || v >= n {
			return 0, 0, fmt.Errorf("muchie invalida (%d, %d)", u, v)
		}
		adj[u] = append(adj[u], v)
		if u != v {
			adj[v] = append(adj[v], u)
		}
	}

	if !esteGrafConexDinSursa(n, adj, s) {
		return 0, 0, fmt.Errorf("graful nu este conex: nu toate nodurile sunt accesibile din nodul %d", s)
	}

	if n == 1 {
		return 0, 0, nil
	}

	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	inbox := make([]chan Message, n)
	pushTrigger := make([]chan struct{}, n)
	commitTrigger := make([]chan struct{}, n)
	for i := 0; i < n; i++ {
		inbox[i] = make(chan Message, n)
		pushTrigger[i] = make(chan struct{})
		commitTrigger[i] = make(chan struct{})
	}
	pushDone := make(chan int, n)
	commitDone := make(chan bool, n)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		initial := StateS
		if i == s {
			initial = StateI
		}
		wg.Add(1)
		rng := rand.New(rand.NewSource(seed + int64(i)*1000003))
		go nodSI(i, initial, adj[i], inbox, pushTrigger[i], pushDone, commitTrigger[i], commitDone, rng, &wg)
	}

	defer func() {
		for i := 0; i < n; i++ {
			close(pushTrigger[i])
			close(commitTrigger[i])
		}
		wg.Wait()
	}()

	rounds := 0
	totalMessages := 0

	for {
		rounds++
		for i := 0; i < n; i++ {
			pushTrigger[i] <- struct{}{}
		}
		for i := 0; i < n; i++ {
			totalMessages += <-pushDone
		}

		for i := 0; i < n; i++ {
			commitTrigger[i] <- struct{}{}
		}
		infected := 0
		for i := 0; i < n; i++ {
			if <-commitDone {
				infected++
			}
		}

		if infected == n {
			break
		}
	}

	return rounds, totalMessages, nil
}

func citestePereche(input *bufio.Scanner) (int, int, error) {
	if !input.Scan() {
		return 0, 0, fmt.Errorf("date de intrare incomplete")
	}
	fields := strings.Fields(input.Text())
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("linie invalida: sunt necesare 2 numere intregi")
	}
	u, errU := strconv.Atoi(fields[0])
	v, errV := strconv.Atoi(fields[1])
	if errU != nil || errV != nil {
		return 0, 0, fmt.Errorf("valori invalide pentru muchie")
	}
	return u, v, nil
}

func exercitiul1(input *bufio.Scanner) {
	fmt.Println("\nExercitiul 1: Model epidemic SI (Anti-entropy, Push)")
	fmt.Println("Introdu n, m, s, apoi cele m muchii (u v):")

	if !input.Scan() {
		fmt.Println("Date de intrare incomplete.")
		return
	}
	header := strings.Fields(input.Text())
	if len(header) != 3 {
		fmt.Println("Date invalide: introdu n, m si s pe aceeasi linie.")
		return
	}
	n, errN := strconv.Atoi(header[0])
	m, errM := strconv.Atoi(header[1])
	s, errS := strconv.Atoi(header[2])
	if errN != nil || errM != nil || errS != nil || n < 1 || m < 0 || s < 0 || s >= n {
		fmt.Println("Date invalide: verifica n >= 1, m >= 0 si 0 <= s < n.")
		return
	}

	edges := make([][2]int, m)
	for i := 0; i < m; i++ {
		u, v, err := citestePereche(input)
		if err != nil {
			fmt.Println("Eroare la citirea muchiei:", err)
			return
		}
		edges[i] = [2]int{u, v}
	}

	rounds, totalMessages, err := simuleazaSI(n, edges, s, 0)
	if err != nil {
		fmt.Println("Eroare la simulare:", err)
		return
	}

	fmt.Println(rounds)
	fmt.Println(totalMessages)
}
