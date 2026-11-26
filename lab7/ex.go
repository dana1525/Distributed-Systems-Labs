// Consens bizantin prin Phase King: s+2 faze de vot majoritar cu lideri care se schimba prin rotatie.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sync"
)

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau 2
type Message struct {
	SenderID int
	Round    int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value    int // 0 sau 1
}

type Node struct {
	id          int
	x           int // starea curenta x_i(t)
	s           int
	n           int  // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox       chan Message
}

func readInput(r io.Reader) ([]Node, error) {
	in := bufio.NewReader(r)

	var n, s int
	_, err := fmt.Fscan(in, &n, &s)
	if err != nil {
		return nil, err
	}

	if n <= 4*s {
		return nil, errors.New("numarul s de defecte bizantine trebuie sa fie < n/4")
	}

	nodes := make([]Node, n)
	for i := range n {
		var x int
		_, err := fmt.Fscan(in, &x)
		if err != nil {
			return nil, err
		}
		// un nod n primeste maxim n mesaje intr-o runda
		nodes[i] = Node{i, x, s, n, false, make(chan Message, n+1)}
	}

	return nodes, nil
}

func decideByzantine(nodes []Node) {
	noByzantine := 0
	for i := range nodes {
		if noByzantine < nodes[0].s && rand.Intn(2) == 0 {
			nodes[i].isByzantine = true
			noByzantine++
		}
	}
}

func bcastState(nodes []Node, i int) {
	for j := range nodes { // pentru fiecare destinatar
		if nodes[i].isByzantine { // daca emitatorul e bizantin
			nodes[i].x = rand.Intn(2) // trimite valoare aleatorie
		}
		nodes[j].inbox <- Message{i, 1, nodes[i].x}
	}
}

func bcastTie(nodes []Node, i int, maj int) {
	for j := range nodes {
		if nodes[i].isByzantine {
			maj = rand.Intn(2)
		}
		nodes[j].inbox <- Message{i, 2, maj}
	}

}

func majority(U []Message, nodes []Node) (int, int, int) {
	ones := 0
	for i := range U {
		if U[i].Value == 1 {
			ones += 1
		}
	}
	if ones >= nodes[0].n/2+1 {
		return 1, ones, len(nodes) - ones
	}
	return 0, ones, len(nodes) - ones
}

func runRound(nodes []Node, t int) {
	n := len(nodes)
	majArr := make([]int, n)  // Majority(t) al fiecarui nod
	multArr := make([]int, n) // mult(t) al fiecarui nod
	wg := sync.WaitGroup{}

	// runda 1: toate nodurile difuzeaza
	for i := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bcastState(nodes, i)
		}()
	}
	wg.Wait() // asteptam ca toate mesajele sa fie livrate

	// runda 1: toate nodurile citesc din inbox si calculeaza
	for i := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			U := make([]Message, 0, n)
			for k := 0; k < n; k++ {
				U = append(U, <-nodes[i].inbox) // nodul i isi citeste inboxul de n ori
			}
			maj, ones, zeros := majority(U, nodes)
			majArr[i] = maj
			if maj == 1 {
				multArr[i] = ones
			} else {
				multArr[i] = zeros
			}
		}()
	}
	wg.Wait()

	// runda 2: doar liderul t difuzeaza
	wg.Add(1)
	go func() {
		defer wg.Done()
		bcastTie(nodes, t, majArr[t])
	}()
	wg.Wait()

	// runda 2: fiecare nod primeste si isi actualizeaza starea
	for i := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tie := (<-nodes[i].inbox).Value
			// mult(t) > n/2 + s  <=>  2*mult > n + 2s
			if 2*multArr[i] > n+2*nodes[0].s {
				nodes[i].x = majArr[i]
			} else {
				nodes[i].x = tie
			}
		}()
	}
	wg.Wait()
}

func main() {
	nodes, err := readInput(os.Stdin)
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}
	decideByzantine(nodes)

	for r := 0; r <= nodes[0].s+1; r++ { // nodes[r] - liderul
		runRound(nodes, r)
	}

	for i := range nodes {
		if !nodes[i].isByzantine {
			fmt.Println(nodes[i].x)
			break
		}
	}
}
