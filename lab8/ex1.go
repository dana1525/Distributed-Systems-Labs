package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type Message struct {
	Type  string // "UPDATE", "ACK", "FORWARD", "WRITE", "READ"
	From  int
	Val   int
	Reply chan int
}

type Operation struct {
	Type string // "R", "W"
	Id   int
	Val  int
}

func readInput(r io.Reader) ([]Operation, int, error) {
	in := bufio.NewReader(r)

	var n, m int
	_, err := fmt.Fscan(in, &n, &m)
	if err != nil {
		return nil, 0, err
	}

	operations := make([]Operation, 0, m)
	for range m {
		var op string
		var id, val int
		_, err := fmt.Fscan(in, &op, &id)
		if err != nil {
			return nil, 0, err
		}
		if op == "W" {
			if _, err := fmt.Fscan(in, &val); err != nil {
				return nil, 0, err
			}
		}
		operations = append(operations, Operation{Type: op, Id: id, Val: val})
	}

	return operations, n, nil
}

func primaryWrite(n int, x *int, val int, inboxes []chan Message) {
	*x = val // nodul principal isi actualizeaza copia locala

	for i := 1; i < n; i++ { // W3 trimite UPDATE catre fiecare backup
		inboxes[i] <- Message{Type: "UPDATE", From: 0, Val: val}
	}

	for i := 1; i < n; i++ { // W4 asteapta cate un ACK de la fiecare backup
		<-inboxes[0]
	}
}

func node(id, n int, inboxes []chan Message) {
	x := 0
	for msg := range inboxes[id] {
		switch msg.Type {
		case "READ":
			msg.Reply <- x
		case "WRITE":
			if id != 0 {
				inboxes[0] <- Message{Type: "FORWARD", From: id, Val: msg.Val, Reply: msg.Reply}
			} else {
				primaryWrite(n, &x, msg.Val, inboxes)
				msg.Reply <- 1 // W5 - confirmare catre client
			}
		case "FORWARD": // doar nodul 0
			primaryWrite(n, &x, msg.Val, inboxes)
			msg.Reply <- 1 // W5 - reply-ul clientului initial
		case "UPDATE": // doar backup
			x = msg.Val
			inboxes[0] <- Message{Type: "ACK", From: id}
		}
	}
}

func main() {
	operations, n, err := readInput(os.Stdin)
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}

	// cream casutele postale (cu buffer, ca sa nu apara deadlock-uri)
	inboxes := make([]chan Message, n)
	for i := range inboxes {
		inboxes[i] = make(chan Message, n+1)
	}

	// pornim fiecare nod ca goroutina
	for i := 0; i < n; i++ {
		go node(i, n, inboxes)
	}

	for _, op := range operations {
		reply := make(chan int)
		if op.Type == "R" {
			inboxes[op.Id] <- Message{Type: "READ", From: op.Id, Reply: reply}
			fmt.Println(<-reply)
		} else {
			inboxes[op.Id] <- Message{Type: "WRITE", From: op.Id, Val: op.Val, Reply: reply}
			<-reply // blocam pana vine W5, abia apoi trecem la urmatoarea operatie
		}
	}

	for _, c := range inboxes {
		close(c)
	}
}
