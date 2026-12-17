package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sync"
)

type Message struct {
	From int
}

func readInput(r io.Reader) ([][]int, int, int, error) {
	in := bufio.NewReader(r)

	var n, m, s int
	_, err := fmt.Fscan(in, &n, &m, &s)
	if err != nil {
		return nil, 0, 0, err
	}

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		if _, err := fmt.Fscan(in, &u, &v); err != nil {
			return nil, 0, 0, err
		}
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	return adj, n, s, nil
}

func node(id int, neighbors []int, inboxes []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	j := neighbors[rand.Intn(len(neighbors))]
	inboxes[j] <- Message{From: id}
}

func main() {
	adj, n, s, err := readInput(os.Stdin)
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}

	inboxes := make([]chan Message, n)
	for i := range inboxes {
		inboxes[i] = make(chan Message, n)
	}

	infected := make([]bool, n)
	infected[s] = true
	count := 1
	rounds, messages := 0, 0
	for count < n { // daca nu am infectat pe toata lumea
		rounds++
		var wg sync.WaitGroup
		for i := 0; i < n; i++ { // fiecare nod infectat alege un vecin
			if infected[i] {
				wg.Add(1)
				go node(i, adj[i], inboxes, &wg)
			}
		}
		wg.Wait()

		for i := 0; i < n; i++ {
			for len(inboxes[i]) > 0 { // un nod poate primi mai multe mesaje intr-o runda, deci golim canalul
				<-inboxes[i]
				messages++
				if infected[i] == false {
					infected[i] = true
					count++
				}
			}
		}
	}

	fmt.Println(rounds)
	fmt.Println(messages)
}
