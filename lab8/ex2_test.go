package main

import (
	"sync"
	"testing"
)

func TestLocalWriteTransferAndSync(t *testing.T) {
	canale := make([]chan mesajLocalWrite, 3)
	var wg sync.WaitGroup
	for i := range canale {
		canale[i] = make(chan mesajLocalWrite)
	}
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
	comanda := func(id int, tip string, valoare int) int {
		t.Helper()
		raspuns := make(chan int)
		canale[id] <- mesajLocalWrite{tip: tip, valoare: valoare, raspuns: raspuns}
		return <-raspuns
	}
	verifica := func(id, asteptat int) {
		t.Helper()
		if rezultat := comanda(id, "R", 0); rezultat != asteptat {
			t.Errorf("nodul %d: citit %d, asteptat %d", id, rezultat, asteptat)
		}
	}
	comanda(1, "W", 10)
	verifica(0, 0)
	verifica(1, 10)
	comanda(2, "W", 25)
	verifica(1, 10)
	verifica(2, 25)
	comanda(0, "SYNC", 0)
	for i := range canale {
		verifica(i, 25)
	}
}
