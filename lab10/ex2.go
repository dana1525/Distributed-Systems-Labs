package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"sync"
)

type Message struct {
	From  int
	Value float64
}

func readInput(r io.Reader) ([]float64, [][2]int, int, error) {
	in := bufio.NewReader(r)

	var n, m, k int
	_, err := fmt.Fscan(in, &n, &m, &k)
	if err != nil {
		return nil, nil, 0, err
	}

	values := make([]float64, n)
	for i := 0; i < n; i++ {
		if _, err := fmt.Fscan(in, &values[i]); err != nil {
			return nil, nil, 0, err
		}
	}

	edges := make([][2]int, 0, m)
	for i := 0; i < m; i++ {
		var u, v int
		if _, err := fmt.Fscan(in, &u, &v); err != nil {
			return nil, nil, 0, err
		}
		edges = append(edges, [2]int{u, v})
	}

	return values, edges, k, nil
}

func node(me, other int, values []float64, inboxes []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	inboxes[other] <- Message{From: me, Value: values[me]} // valoarea nodului curent in celalalt canal
	msg := <-inboxes[me]                                   // valoarea celuilalt, din canalul nodului curent
	values[me] = (values[me] + msg.Value) / 2
}

func main() {
	values, edges, k, err := readInput(os.Stdin)
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}
	n := len(values)

	inboxes := make([]chan Message, n)
	for i := range inboxes {
		inboxes[i] = make(chan Message, 1)
	}

	if len(edges) == 0 {
		k = 0 // nu exista nicio muchie pe care sa comunice
	}

	for range k {
		e := edges[rand.Intn(len(edges))]
		i, j := e[0], e[1]

		var wg sync.WaitGroup
		wg.Add(2)
		go node(i, j, values, inboxes, &wg)
		go node(j, i, values, inboxes, &wg)
		wg.Wait()
	}

	consens := true
	for _, v := range values {
		if math.Abs(v-values[0]) >= 1e-4 {
			consens = false
			break
		}
	}

	if consens {
		fmt.Printf("Consens: %.4f\n", values[0])
	} else {
		for i, v := range values {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", v)
		}
		fmt.Println()
	}
}
