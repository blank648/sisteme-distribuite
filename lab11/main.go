package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sync"
)

type Message struct {
	degree int
	vector []float64
}

type Neighbor struct {
	in  <-chan Message
	out chan<- Message
}

func runNode(
	id int,
	a []float64,
	b float64,
	rounds int,
	neighbors []Neighbor,
	results [][]float64,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	n := len(a)
	deg := len(neighbors)

	for _, nb := range neighbors {
		nb.out <- Message{degree: deg}
	}

	weights := make([]float64, deg)
	weightSum := 0.0
	for j, nb := range neighbors {
		msg := <-nb.in
		w := 1.0 / float64(1+max(deg, msg.degree))
		weights[j] = w
		weightSum += w
	}
	wSelf := 1.0 - weightSum

	normSq := 0.0
	for k := 0; k < n; k++ {
		normSq += a[k] * a[k]
	}

	x := make([]float64, n)

	for t := 0; t < rounds; t++ {
		for _, nb := range neighbors {
			nb.out <- Message{vector: x}
		}

		z := make([]float64, n)
		for k := 0; k < n; k++ {
			z[k] = wSelf * x[k]
		}

		for j, nb := range neighbors {
			msg := <-nb.in
			w := weights[j]
			for k := 0; k < n; k++ {
				z[k] += w * msg.vector[k]
			}
		}

		next := make([]float64, n)
		if normSq > 0 {
			dot := 0.0
			for k := 0; k < n; k++ {
				dot += a[k] * z[k]
			}
			coeff := (dot - b) / normSq
			for k := 0; k < n; k++ {
				next[k] = z[k] - coeff*a[k]
			}
		} else {
			copy(next, z)
		}

		x = next
	}

	results[id] = x
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var m, n, e, rounds int
	if _, err := fmt.Fscan(reader, &m, &n, &e, &rounds); err != nil || m < 1 || n < 1 || e < 0 || rounds < 0 {
		fmt.Fprintln(os.Stderr, "Date invalide: sunt necesare m >= 1, n >= 1, e >= 0, T >= 0.")
		os.Exit(1)
	}

	a := make([][]float64, m)
	b := make([]float64, m)
	for i := 0; i < m; i++ {
		a[i] = make([]float64, n)
		for k := 0; k < n; k++ {
			if _, err := fmt.Fscan(reader, &a[i][k]); err != nil {
				fmt.Fprintln(os.Stderr, "Date invalide la citirea coeficientilor matricei A.")
				os.Exit(1)
			}
		}
		if _, err := fmt.Fscan(reader, &b[i]); err != nil {
			fmt.Fprintln(os.Stderr, "Date invalide la citirea vectorului b.")
			os.Exit(1)
		}
	}

	neighbors := make([][]Neighbor, m)
	seenEdges := make(map[[2]int]bool, e)
	for i := 0; i < e; i++ {
		var u, v int
		if _, err := fmt.Fscan(reader, &u, &v); err != nil || u < 0 || u >= m || v < 0 || v >= m || u == v {
			fmt.Fprintln(os.Stderr, "Date invalide la citirea muchiilor.")
			os.Exit(1)
		}
		key := [2]int{min(u, v), max(u, v)}
		if seenEdges[key] {
			continue
		}
		seenEdges[key] = true

		chUV := make(chan Message, 1)
		chVU := make(chan Message, 1)

		neighbors[u] = append(neighbors[u], Neighbor{in: chVU, out: chUV})
		neighbors[v] = append(neighbors[v], Neighbor{in: chUV, out: chVU})
	}

	results := make([][]float64, m)
	var wg sync.WaitGroup
	for i := 0; i < m; i++ {
		wg.Add(1)
		go runNode(i, a[i], b[i], rounds, neighbors[i], results, &wg)
	}
	wg.Wait()

	for i := 0; i < m; i++ {
		for k, val := range results[i] {
			if k > 0 {
				fmt.Print(" ")
			}
			if math.Abs(val) < 5e-5 {
				val = 0
			}
			fmt.Printf("%.4f", val)
		}
		fmt.Println()
	}
}
