package main

import (
	"bufio"
	"math"
	"strings"
	"testing"
)

func TestSimuleazaSIExemplu(t *testing.T) {
	edges := [][2]int{
		{0, 1},
		{0, 2},
		{1, 2},
		{2, 3},
	}

	rounds, msgs, err := simuleazaSI(4, edges, 0, 42)
	if err != nil {
		t.Fatalf("simuleazaSI a returnat eroare neasteptata: %v", err)
	}
	// Nodul 3 este la distanta 2 de nodul 0, deci sunt necesare cel putin 2 runde.
	if rounds < 2 {
		t.Errorf("numar de runde prea mic: %d (minim 2)", rounds)
	}
	if msgs < rounds {
		t.Errorf("numar de mesaje (%d) nu poate fi mai mic decat numarul de runde (%d)", msgs, rounds)
	}
}

func TestSimuleazaSINodUnic(t *testing.T) {
	rounds, msgs, err := simuleazaSI(1, nil, 0, 1)
	if err != nil {
		t.Fatalf("eroare neasteptata pentru n=1: %v", err)
	}
	if rounds != 0 || msgs != 0 {
		t.Errorf("asteptat (0, 0) pentru n=1, obtinut (%d, %d)", rounds, msgs)
	}
}

func TestSimuleazaSIErori(t *testing.T) {
	if _, _, err := simuleazaSI(4, [][2]int{{0, 1}}, 0, 1); err == nil {
		t.Error("asteptata eroare pentru graf neconex")
	}
	if _, _, err := simuleazaSI(0, nil, 0, 1); err == nil {
		t.Error("asteptata eroare pentru n=0")
	}
	if _, _, err := simuleazaSI(3, [][2]int{{0, 1}, {1, 2}}, 3, 1); err == nil {
		t.Error("asteptata eroare pentru nod initial invalid")
	}
	if _, _, err := simuleazaSI(3, [][2]int{{0, 5}}, 0, 1); err == nil {
		t.Error("asteptata eroare pentru muchie invalida")
	}
}

func TestAverageGossipExempluExact(t *testing.T) {
	initial := []float64{1.0, 7.0, 3.4, 2.5}
	seq := [][2]int{{0, 1}, {1, 2}, {0, 3}}

	vals, consens, _, err := simuleazaAverageGossipCuSecventa(4, initial, seq)
	if err != nil {
		t.Fatalf("eroare neasteptata: %v", err)
	}
	if consens {
		t.Fatal("nu trebuia atins consensul dupa doar 3 iteratii in exemplul dat")
	}

	expected := []float64{3.25, 3.7, 3.7, 3.25}
	for i := range expected {
		if math.Abs(vals[i]-expected[i]) > 1e-9 {
			t.Errorf("nodul %d: obtinut %.6f, asteptat %.6f", i, vals[i], expected[i])
		}
	}

	formatted := formateazaRezultatGossip(vals, consens, 0)
	if formatted != "3.2500 3.7000 3.7000 3.2500" {
		t.Errorf("formatare incorecta: %q", formatted)
	}
}

func TestAverageGossipConvergentaLaConsens(t *testing.T) {
	initial := []float64{1.0, 7.0, 3.4, 2.5}
	edges := [][2]int{{0, 1}, {1, 2}, {0, 3}}

	vals, consens, avg, err := simuleazaAverageGossip(4, initial, edges, 300, 123)
	if err != nil {
		t.Fatalf("eroare neasteptata: %v", err)
	}
	if !consens {
		t.Fatalf("asteptat consens dupa 300 de iteratii, valori finale: %v", vals)
	}

	expectedMean := (1.0 + 7.0 + 3.4 + 2.5) / 4.0
	if math.Abs(avg-expectedMean) > consensusEpsilon {
		t.Errorf("media consensului %.6f difera de media initiala %.6f", avg, expectedMean)
	}
	if got := formateazaRezultatGossip(vals, consens, avg); got != "Consens: 3.4750" {
		t.Errorf("formatare consens incorecta: %q", got)
	}
}

func TestAverageGossipErori(t *testing.T) {
	if _, _, _, err := simuleazaAverageGossip(3, []float64{1, 2, 3}, nil, 5, 1); err == nil {
		t.Error("asteptata eroare cand nu exista muchii si k > 0")
	}
	if _, _, _, err := simuleazaAverageGossip(3, []float64{1, 2}, [][2]int{{0, 1}}, 1, 1); err == nil {
		t.Error("asteptata eroare cand numarul de valori initiale nu coincide cu n")
	}
}

func TestExercitiiScannerIntegration(t *testing.T) {
	input1 := "4 4 0\n0 1\n0 2\n1 2\n2 3\n"
	exercitiul1(bufio.NewScanner(strings.NewReader(input1)))

	input2 := "4 3 200\n1.0 7.0 3.4 2.5\n0 1\n1 2\n0 3\n"
	exercitiul2(bufio.NewScanner(strings.NewReader(input2)))
}
