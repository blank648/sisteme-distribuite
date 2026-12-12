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

const consensusEpsilon = 1e-4

type gossipCmd struct {
	partner int
	query   bool
	done    chan<- struct{}
	reply   chan<- float64
}

func nodAverageGossip(
	id int,
	initial float64,
	cmds <-chan gossipCmd,
	peerCh []chan float64,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	val := initial
	for cmd := range cmds {
		if cmd.query {
			cmd.reply <- val
			continue
		}
		peerCh[cmd.partner] <- val
		other := <-peerCh[id]
		val = (val + other) / 2.0
		cmd.done <- struct{}{}
	}
}

func verificaConsens(values []float64) (bool, float64) {
	if len(values) == 0 {
		return false, 0
	}
	minVal, maxVal := values[0], values[0]
	sum := 0.0
	for _, v := range values {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		sum += v
	}
	avg := sum / float64(len(values))
	return (maxVal - minVal) <= consensusEpsilon, avg
}

// simuleazaAverageGossipCuSecventa executa algoritmul Average Gossip Push-Pull
// folosind gorutine pentru noduri pe o secventa data de muchii.
func simuleazaAverageGossipCuSecventa(
	n int,
	initialValues []float64,
	edgeSequence [][2]int,
) ([]float64, bool, float64, error) {
	if n < 1 {
		return nil, false, 0, fmt.Errorf("numarul de noduri trebuie sa fie cel putin 1")
	}
	if len(initialValues) != n {
		return nil, false, 0, fmt.Errorf("sunt necesare exact %d valori initiale", n)
	}
	for _, e := range edgeSequence {
		if e[0] < 0 || e[0] >= n || e[1] < 0 || e[1] >= n {
			return nil, false, 0, fmt.Errorf("muchie invalida (%d, %d)", e[0], e[1])
		}
	}

	cmds := make([]chan gossipCmd, n)
	peerCh := make([]chan float64, n)
	for i := 0; i < n; i++ {
		cmds[i] = make(chan gossipCmd)
		peerCh[i] = make(chan float64, 1)
	}

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go nodAverageGossip(i, initialValues[i], cmds[i], peerCh, &wg)
	}

	defer func() {
		for i := 0; i < n; i++ {
			close(cmds[i])
		}
		wg.Wait()
	}()

	done := make(chan struct{}, 2)
	for _, e := range edgeSequence {
		u, v := e[0], e[1]
		if u == v {
			continue
		}
		cmds[u] <- gossipCmd{partner: v, done: done}
		cmds[v] <- gossipCmd{partner: u, done: done}
		<-done
		<-done
	}

	finalValues := make([]float64, n)
	reply := make(chan float64, 1)
	for i := 0; i < n; i++ {
		cmds[i] <- gossipCmd{query: true, reply: reply}
		finalValues[i] = <-reply
	}

	consens, avg := verificaConsens(finalValues)
	return finalValues, consens, avg, nil
}

// simuleazaAverageGossip alege aleator k muchii din topologie si ruleaza Push-Pull.
func simuleazaAverageGossip(
	n int,
	initialValues []float64,
	edges [][2]int,
	k int,
	seed int64,
) ([]float64, bool, float64, error) {
	if k < 0 {
		return nil, false, 0, fmt.Errorf("numarul de iteratii k nu poate fi negativ")
	}
	for _, e := range edges {
		if e[0] < 0 || e[0] >= n || e[1] < 0 || e[1] >= n {
			return nil, false, 0, fmt.Errorf("muchie invalida (%d, %d)", e[0], e[1])
		}
	}
	if len(edges) == 0 && k > 0 {
		return nil, false, 0, fmt.Errorf("nu exista muchii in topologie pentru a executa %d iteratii", k)
	}

	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(seed))

	sequence := make([][2]int, k)
	for i := 0; i < k; i++ {
		sequence[i] = edges[rng.Intn(len(edges))]
	}

	return simuleazaAverageGossipCuSecventa(n, initialValues, sequence)
}

func formateazaRezultatGossip(values []float64, consens bool, avg float64) string {
	if consens {
		return fmt.Sprintf("Consens: %.4f", avg)
	}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = fmt.Sprintf("%.4f", v)
	}
	return strings.Join(parts, " ")
}

func exercitiul2(input *bufio.Scanner) {
	fmt.Println("\nExercitiul 2: Average Gossip (Push-Pull)")
	fmt.Println("Introdu n, m, k, valorile initiale x0..x_{n-1}, apoi cele m muchii (u v):")

	if !input.Scan() {
		fmt.Println("Date de intrare incomplete.")
		return
	}
	header := strings.Fields(input.Text())
	if len(header) != 3 {
		fmt.Println("Date invalide: introdu n, m si k pe aceeasi linie.")
		return
	}
	n, errN := strconv.Atoi(header[0])
	m, errM := strconv.Atoi(header[1])
	k, errK := strconv.Atoi(header[2])
	if errN != nil || errM != nil || errK != nil || n < 1 || m < 0 || k < 0 {
		fmt.Println("Date invalide: verifica n >= 1, m >= 0 si k >= 0.")
		return
	}

	if !input.Scan() {
		fmt.Println("Date de intrare incomplete (lipsesc valorile initiale).")
		return
	}
	valFields := strings.Fields(input.Text())
	if len(valFields) != n {
		fmt.Printf("Date invalide: sunt necesare exact %d valori initiale.\n", n)
		return
	}
	initialValues := make([]float64, n)
	for i, f := range valFields {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			fmt.Println("Valoare initiala invalida:", f)
			return
		}
		initialValues[i] = v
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

	values, consens, avg, err := simuleazaAverageGossip(n, initialValues, edges, k, 0)
	if err != nil {
		fmt.Println("Eroare la simulare:", err)
		return
	}

	fmt.Println(formateazaRezultatGossip(values, consens, avg))
}
