package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type Message struct {
	Type  string // "UPDATE", "ACK", "FORWARD", "WRITE", "READ", "SYNC", "TRANSFER_REQ", "TRANSFER", "NEWPRIMARY"
	From  int
	Val   int
	Reply chan int
}

type Operation struct {
	Type string // "R", "W", "SYNC"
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
		_, err := fmt.Fscan(in, &op)
		if err != nil {
			return nil, 0, err
		}
		if op == "R" || op == "W" {
			if _, err := fmt.Fscan(in, &id); err != nil {
				return nil, 0, err
			}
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

func syncBackups(id int, n int, x int, inboxes []chan Message) {
	for i := 0; i < n; i++ {
		if i != id {
			inboxes[i] <- Message{Type: "UPDATE", From: id, Val: x}
		}
	}
	for i := 0; i < n-1; i++ {
		<-inboxes[id] // doar ACK-uri pot ajunge acum
	}
}

func node(id, n int, inboxes []chan Message) {
	x := 0
	primary := 0 // fiecare nod stie cine este nodul primar
	for msg := range inboxes[id] {
		switch msg.Type {
		case "READ":
			msg.Reply <- x
		case "WRITE": // fara propagare
			if id != primary {
				inboxes[primary] <- Message{Type: "TRANSFER_REQ", From: id}
				x = (<-inboxes[id]).Val // primim valoarea curenta a lui x
				for j := 0; j < n; j++ {
					if j != id {
						inboxes[j] <- Message{Type: "NEWPRIMARY", From: id, Val: id}
					}
				}
				primary = id
			}
			x = msg.Val    // scriere locala
			msg.Reply <- 1 // W3 - confirmare imediata
		case "TRANSFER_REQ": // nodul primar vechi
			inboxes[msg.From] <- Message{Type: "TRANSFER", From: id, Val: x}
		case "NEWPRIMARY":
			primary = msg.Val
		case "SYNC":
			if primary != id {
				inboxes[primary] <- msg
			} else {
				syncBackups(id, n, x, inboxes)
				msg.Reply <- 1
			}
		case "UPDATE":
			x = msg.Val
			inboxes[msg.From] <- Message{Type: "ACK", From: id} // catre msg.From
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
		switch op.Type {
		case "R":
			inboxes[op.Id] <- Message{Type: "READ", From: op.Id, Reply: reply}
			fmt.Println(<-reply)
		case "W":
			inboxes[op.Id] <- Message{Type: "WRITE", From: op.Id, Val: op.Val, Reply: reply}
			<-reply
		case "SYNC":
			inboxes[0] <- Message{Type: "SYNC", Reply: reply}
			<-reply
		}
	}

	for _, c := range inboxes {
		close(c)
	}
}
