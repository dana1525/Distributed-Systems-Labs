package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
)

type Operation struct {
	Type string // "INS", "DEL", "NOOP", "READ", "SYNC"
	Id   int
	Pos  int
	Char rune
}

type Client struct {
	Doc    []rune // folosim rune pentru a nu avea probleme cu indexarea (un caracter poate avea mai multi octeti)
	Buffer []Operation
	Id     int
	In     chan Operation
	Out    chan Operation
}

type Server struct {
	Doc []rune
	In  chan Operation
	Out []chan Operation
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
		var op Operation
		if _, err := fmt.Fscan(in, &op.Type); err != nil {
			return nil, 0, err
		}

		var err error
		switch op.Type {
		case "INS":
			var s string
			_, err = fmt.Fscan(in, &op.Id, &op.Pos, &s)
			r := []rune(s)
			if err == nil {
				if len(r) != 1 {
					err = fmt.Errorf("expected a single byte, got %q", s)
				} else {
					op.Char = r[0]
				}
			}
		case "DEL":
			_, err = fmt.Fscan(in, &op.Id, &op.Pos)
		case "READ":
			_, err = fmt.Fscan(in, &op.Id)
		case "SYNC":
		default:
			err = fmt.Errorf("unknown type %q", op.Type)
		}
		if err != nil {
			return nil, 0, err
		}
		operations = append(operations, op)
	}
	return operations, n, nil
}

func it(o1 Operation, o2 Operation) Operation { // -> o1'
	if o1.Type == "NOOP" || o2.Type == "NOOP" {
		return o1
	}
	switch {
	case o1.Type == "INS" && o2.Type == "INS":
		if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.Id < o1.Id) {
			o1.Pos++
		}
	case o1.Type == "INS" && o2.Type == "DEL":
		if o2.Pos < o1.Pos {
			o1.Pos--
		}
	case o1.Type == "DEL" && o2.Type == "INS":
		if o2.Pos <= o1.Pos {
			o1.Pos++
		}
	case o1.Type == "DEL" && o2.Type == "DEL":
		if o2.Pos < o1.Pos {
			o1.Pos--
		} else if o2.Pos == o1.Pos {
			o1.Type = "NOOP"
		}
	}
	return o1
}

func apply(doc []rune, op Operation) []rune {
	switch op.Type {
	case "INS":
		doc = append(doc, 0)
		copy(doc[op.Pos+1:], doc[op.Pos:])
		doc[op.Pos] = op.Char
	case "DEL":
		doc = append(doc[:op.Pos], doc[op.Pos+1:]...)
	}
	return doc
}

func (c *Client) receive(S Operation) {
	var tmpBuffer []Operation
	for L := range c.Buffer {
		lPrim := it(c.Buffer[L], S) // L adaptata la s
		sPrim := it(S, c.Buffer[L])
		tmpBuffer = append(tmpBuffer, lPrim)
		S = sPrim
	}
	c.Buffer = tmpBuffer
	c.Doc = apply(c.Doc, S)
}

func (c *Client) run(wg *sync.WaitGroup) {
	for s := range c.In {
		c.receive(s)
		wg.Done()
	}
}

func (c *Client) localOp(op Operation) {
	c.Doc = apply(c.Doc, op)
	c.Buffer = append(c.Buffer, op)
}

func (s *Server) run() {
	for op := range s.In {
		s.Doc = apply(s.Doc, op)
		for i := range s.Out {
			if i != op.Id {
				s.Out[i] <- op
			}
		}
	}
}

func main() {
	operations, n, err := readInput(os.Stdin)
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}

	server := &Server{In: make(chan Operation), Out: make([]chan Operation, n)}
	clients := make([]*Client, n)
	for i := range n {
		ch := make(chan Operation)
		server.Out[i] = ch
		clients[i] = &Client{Id: i, In: ch, Out: server.In}
	}

	var wg sync.WaitGroup
	go server.run()
	for i := range n {
		go clients[i].run(&wg)
	}

	for _, op := range operations {
		switch op.Type {
		case "INS", "DEL":
			clients[op.Id].localOp(op)
		case "READ":
			fmt.Printf("\"%s\"\n", string(clients[op.Id].Doc))
		case "SYNC":
			for id := range n {
				c := clients[id]
				for _, o := range c.Buffer {
					wg.Add(n - 1)
					c.Out <- o
					wg.Wait()
				}
				c.Buffer = nil
			}
		}
	}
}
