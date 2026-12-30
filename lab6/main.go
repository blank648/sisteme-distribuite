package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
}

type RoundMsg struct {
	crashed bool
	items   []Info
}

type RoundCtrl struct {
	round       int
	crash       bool
	partialSend int
}

type RoundReport struct {
	id      int
	crashed bool
	items   []Info
}

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0

	for src := 0; src < n; src++ {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1
			}
			if d > diam {
				diam = d
			}
		}
	}

	return diam
}

func snapshot(m Memory) []Info {
	items := make([]Info, 0, len(m))
	for info := range m {
		items = append(items, info)
	}
	return items
}

func runNode(
	node Node,
	inChans []<-chan RoundMsg,
	outChans []chan<- RoundMsg,
	ctrlChan <-chan RoundCtrl,
	reportChan chan<- RoundReport,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	crashed := false
	for ctrl := range ctrlChan {
		if crashed {
			for _, out := range outChans {
				out <- RoundMsg{crashed: true}
			}
			for _, in := range inChans {
				<-in
			}
			reportChan <- RoundReport{id: node.ID, crashed: true}
			continue
		}

		items := snapshot(node.M)
		if ctrl.crash {
			crashed = true
			for j, out := range outChans {
				if j < ctrl.partialSend {
					out <- RoundMsg{items: items}
				} else {
					out <- RoundMsg{crashed: true}
				}
			}
			for _, in := range inChans {
				<-in
			}
			reportChan <- RoundReport{id: node.ID, crashed: true}
			continue
		}

		for _, out := range outChans {
			out <- RoundMsg{items: items}
		}
		for _, in := range inChans {
			msg := <-in
			if !msg.crashed {
				for _, info := range msg.items {
					node.M[info] = struct{}{}
				}
			}
		}
		reportChan <- RoundReport{id: node.ID, crashed: false, items: snapshot(node.M)}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	readNonEmpty := func() ([]string, bool) {
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) > 0 {
				return fields, true
			}
		}
		return nil, false
	}

	header, ok := readNonEmpty()
	if !ok || len(header) != 2 {
		fmt.Fprintln(os.Stderr, "Date invalide: sunt necesare n si s.")
		os.Exit(1)
	}
	n, errN := strconv.Atoi(header[0])
	s, errS := strconv.Atoi(header[1])
	if errN != nil || errS != nil || n < 1 || s < 0 {
		fmt.Fprintln(os.Stderr, "Date invalide: n >= 1 si s >= 0.")
		os.Exit(1)
	}

	tokenFields, ok := readNonEmpty()
	if !ok || len(tokenFields) != n {
		fmt.Fprintln(os.Stderr, "Date invalide: sunt necesare n valori pentru token-uri.")
		os.Exit(1)
	}
	tokens := make([]int, n)
	for i := 0; i < n; i++ {
		val, err := strconv.Atoi(tokenFields[i])
		if err != nil {
			fmt.Fprintln(os.Stderr, "Date invalide la citirea token-urilor.")
			os.Exit(1)
		}
		tokens[i] = val
	}

	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		if !scanner.Scan() {
			if n == 1 {
				break
			}
			fmt.Fprintln(os.Stderr, "Date invalide: lipsesc liste de adiacenta.")
			os.Exit(1)
		}
		fields := strings.Fields(scanner.Text())
		seen := make(map[int]bool, len(fields))
		for _, f := range fields {
			v, err := strconv.Atoi(f)
			if err != nil || v < 0 || v >= n {
				fmt.Fprintln(os.Stderr, "Date invalide in listele de adiacenta.")
				os.Exit(1)
			}
			if v == i || seen[v] {
				continue
			}
			seen[v] = true
			adj[i] = append(adj[i], v)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Eroare la citire:", err)
		os.Exit(1)
	}

	diam := diametru(adj)
	if diam < 0 {
		fmt.Fprintln(os.Stderr, "Graful nu este tare conex.")
		os.Exit(1)
	}

	inChans := make([][]<-chan RoundMsg, n)
	outChans := make([][]chan<- RoundMsg, n)
	for u := 0; u < n; u++ {
		for _, v := range adj[u] {
			ch := make(chan RoundMsg, 1)
			outChans[u] = append(outChans[u], ch)
			inChans[v] = append(inChans[v], ch)
		}
	}

	ctrlChans := make([]chan RoundCtrl, n)
	reportChan := make(chan RoundReport, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		ctrlChans[i] = make(chan RoundCtrl)
		node := Node{
			ID:        i,
			Neighbors: adj[i],
			M:         Memory{{ID: i, Value: tokens[i]}: {}},
		}
		wg.Add(1)
		go runNode(node, inChans[i], outChans[i], ctrlChans[i], reportChan, &wg)
	}

	rng := rand.New(rand.NewSource(42))
	alive := make([]bool, n)
	for i := range alive {
		alive[i] = true
	}
	crashedCount := 0
	aliveCount := n
	limit := (s + 1) * diam
	stopRound := 0
	var finalReport []Info

	for t := 0; ; t++ {
		crashID := -1
		partialSend := 0
		if t >= 1 && crashedCount < s && aliveCount > 1 && rng.Intn(4) == 0 {
			candidates := make([]int, 0, aliveCount)
			for i := 0; i < n; i++ {
				if alive[i] {
					candidates = append(candidates, i)
				}
			}
			crashID = candidates[rng.Intn(len(candidates))]
			if len(adj[crashID]) > 0 {
				partialSend = rng.Intn(len(adj[crashID]))
			}
			alive[crashID] = false
			crashedCount++
			aliveCount--
		}

		for i := 0; i < n; i++ {
			ctrlChans[i] <- RoundCtrl{
				round:       t,
				crash:       i == crashID,
				partialSend: partialSend,
			}
		}

		var roundResult []Info
		hasResult := false
		for i := 0; i < n; i++ {
			rep := <-reportChan
			if !rep.crashed && !hasResult {
				roundResult = rep.items
				hasResult = true
			}
		}

		if t > limit {
			stopRound = t
			finalReport = roundResult
			break
		}
	}

	for i := 0; i < n; i++ {
		close(ctrlChans[i])
	}
	wg.Wait()

	sort.Slice(finalReport, func(i, j int) bool {
		return finalReport[i].ID < finalReport[j].ID
	})

	fmt.Printf("Diametru: %d\n", diam)
	fmt.Printf("Iteratia de oprire: %d\n", stopRound)
	for i, info := range finalReport {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("(%d, %d)", info.ID, info.Value)
	}
	fmt.Println()
}
