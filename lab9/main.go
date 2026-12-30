package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

type OpKind int

const (
	opNoop OpKind = iota
	opIns
	opDel
)

type Operation struct {
	kind OpKind
	pos  int
	ch   rune
	id   int
}

type MsgKind int

const (
	msgLocalOp MsgKind = iota
	msgRead
	msgSyncFlush
	msgClientOp
	msgServerOp
)

type Message struct {
	kind   MsgKind
	sender int
	op     Operation
	reply  chan string
	ack    chan struct{}
}

func transform(o1, o2 Operation) Operation {
	if o1.kind == opNoop || o2.kind == opNoop {
		return o1
	}

	if o1.kind == opIns && o2.kind == opIns {
		if o2.pos < o1.pos || (o2.pos == o1.pos && o2.id < o1.id) {
			o1.pos++
		}
		return o1
	}

	if o1.kind == opIns && o2.kind == opDel {
		if o2.pos < o1.pos {
			o1.pos--
		}
		return o1
	}

	if o1.kind == opDel && o2.kind == opIns {
		if o2.pos <= o1.pos {
			o1.pos++
		}
		return o1
	}

	if o2.pos < o1.pos {
		o1.pos--
	} else if o2.pos == o1.pos {
		return Operation{kind: opNoop}
	}
	return o1
}

func applyOp(doc []rune, op Operation) []rune {
	switch op.kind {
	case opIns:
		if op.pos < 0 || op.pos > len(doc) {
			return doc
		}
		doc = append(doc, 0)
		copy(doc[op.pos+1:], doc[op.pos:])
		doc[op.pos] = op.ch
	case opDel:
		if op.pos < 0 || op.pos >= len(doc) {
			return doc
		}
		doc = append(doc[:op.pos], doc[op.pos+1:]...)
	}
	return doc
}

func runServer(
	serverChan <-chan Message,
	clientChans []chan Message,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	var doc []rune
	for msg := range serverChan {
		if msg.kind != msgClientOp {
			continue
		}
		doc = applyOp(doc, msg.op)
		for id, ch := range clientChans {
			if id == msg.sender {
				continue
			}
			ack := make(chan struct{})
			ch <- Message{
				kind: msgServerOp,
				op:   msg.op,
				ack:  ack,
			}
			<-ack
		}
		msg.ack <- struct{}{}
	}
}

func runClient(
	id int,
	in <-chan Message,
	serverChan chan<- Message,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	var doc []rune
	var buffer []Operation

	for msg := range in {
		switch msg.kind {
		case msgLocalOp:
			doc = applyOp(doc, msg.op)
			buffer = append(buffer, msg.op)
			msg.ack <- struct{}{}
		case msgRead:
			msg.reply <- string(doc)
		case msgSyncFlush:
			for _, op := range buffer {
				if op.kind == opNoop {
					continue
				}
				ack := make(chan struct{})
				serverChan <- Message{
					kind:   msgClientOp,
					sender: id,
					op:     op,
					ack:    ack,
				}
				<-ack
			}
			buffer = nil
			msg.ack <- struct{}{}
		case msgServerOp:
			remoteOp := msg.op
			newBuffer := make([]Operation, 0, len(buffer))
			for _, localOp := range buffer {
				transformedLocal := transform(localOp, remoteOp)
				remoteOp = transform(remoteOp, localOp)
				if transformedLocal.kind != opNoop {
					newBuffer = append(newBuffer, transformedLocal)
				}
			}
			buffer = newBuffer
			doc = applyOp(doc, remoteOp)
			msg.ack <- struct{}{}
		}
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
		fmt.Fprintln(os.Stderr, "Date invalide: sunt necesare n si m.")
		os.Exit(1)
	}
	n, errN := strconv.Atoi(header[0])
	m, errM := strconv.Atoi(header[1])
	if errN != nil || errM != nil || n < 1 || m < 0 {
		fmt.Fprintln(os.Stderr, "Date invalide: n >= 1 si m >= 0.")
		os.Exit(1)
	}

	serverChan := make(chan Message)
	clientChans := make([]chan Message, n)
	var wgServer sync.WaitGroup
	var wgClients sync.WaitGroup

	for i := 0; i < n; i++ {
		clientChans[i] = make(chan Message)
	}

	wgServer.Add(1)
	go runServer(serverChan, clientChans, &wgServer)

	for i := 0; i < n; i++ {
		wgClients.Add(1)
		go runClient(i, clientChans[i], serverChan, &wgClients)
	}

	shutdown := func() {
		for i := 0; i < n; i++ {
			close(clientChans[i])
		}
		wgClients.Wait()
		close(serverChan)
		wgServer.Wait()
	}

	fail := func(msg string) {
		shutdown()
		fmt.Fprintln(os.Stderr, msg)
		os.Exit(1)
	}

	for i := 0; i < m; i++ {
		fields, ok := readNonEmpty()
		if !ok {
			fail("Date de intrare incomplete.")
		}

		switch fields[0] {
		case "INS":
			if len(fields) != 4 {
				fail("Comanda INS invalida.")
			}
			id, errID := strconv.Atoi(fields[1])
			pos, errPos := strconv.Atoi(fields[2])
			if errID != nil || errPos != nil || id < 0 || id >= n || utf8.RuneCountInString(fields[3]) != 1 {
				fail("Parametri invalizi pentru INS.")
			}
			ch, _ := utf8.DecodeRuneInString(fields[3])
			ack := make(chan struct{})
			clientChans[id] <- Message{
				kind: msgLocalOp,
				op:   Operation{kind: opIns, pos: pos, ch: ch, id: id},
				ack:  ack,
			}
			<-ack
		case "DEL":
			if len(fields) != 3 {
				fail("Comanda DEL invalida.")
			}
			id, errID := strconv.Atoi(fields[1])
			pos, errPos := strconv.Atoi(fields[2])
			if errID != nil || errPos != nil || id < 0 || id >= n {
				fail("Parametri invalizi pentru DEL.")
			}
			ack := make(chan struct{})
			clientChans[id] <- Message{
				kind: msgLocalOp,
				op:   Operation{kind: opDel, pos: pos, id: id},
				ack:  ack,
			}
			<-ack
		case "READ":
			if len(fields) != 2 {
				fail("Comanda READ invalida.")
			}
			id, errID := strconv.Atoi(fields[1])
			if errID != nil || id < 0 || id >= n {
				fail("Parametri invalizi pentru READ.")
			}
			reply := make(chan string)
			clientChans[id] <- Message{
				kind:  msgRead,
				reply: reply,
			}
			fmt.Printf("%q\n", <-reply)
		case "SYNC":
			if len(fields) != 1 {
				fail("Comanda SYNC invalida.")
			}
			for id := 0; id < n; id++ {
				ack := make(chan struct{})
				clientChans[id] <- Message{
					kind: msgSyncFlush,
					ack:  ack,
				}
				<-ack
			}
		default:
			fail("Comanda necunoscuta.")
		}
	}

	if err := scanner.Err(); err != nil {
		fail("Eroare la citire: " + err.Error())
	}

	shutdown()
}
