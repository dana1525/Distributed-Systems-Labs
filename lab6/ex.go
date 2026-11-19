// FloodSet pentru consens in prezenta a cel mult s defecte de tip crash, pe un graf orientat tare conex

package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sort"
)

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		// BFS din nodul src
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
				return -1 // avem un nod la care nu putem ajunge din src
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID         int
	Neighbours []int
	M          Memory
	Crashed    bool
}

func readInput(r io.Reader) ([]Node, int, error) {
	in := bufio.NewReader(r)

	var n, s int
	_, err := fmt.Fscan(in, &n, &s)
	if err != nil {
		return nil, 0, err
	}

	nodes := make([]Node, n)
	for i := range n {
		var token int
		_, err := fmt.Fscan(in, &token)
		if err != nil {
			return nil, 0, err
		}
		nodes[i].ID = i
		nodes[i].M = Memory{Info{i, token}: {}}
	}

	for i := range n {
		for range s + 1 {
			var neighbour int
			_, err := fmt.Fscan(in, &neighbour)
			if err != nil {
				return nil, 0, err
			}
			nodes[i].Neighbours = append(nodes[i].Neighbours, neighbour)
		}
	}

	return nodes, s, nil
}

func chooseCrash(nodes []Node, crashedCount, s int) int {
	// mai intai verificam daca putem sa mai avem crash-uri
	// in 50% din cazuri nu da crash nimic
	if crashedCount >= s || rand.Intn(2) == 0 {
		return -1
	}
	var alive []int
	for i := range nodes {
		if !nodes[i].Crashed {
			alive = append(alive, i)
		}
	}
	if len(alive) == 0 {
		return -1
	}
	return alive[rand.Intn(len(alive))]
}

func sendToNeighbours(nodes []Node, crashing int) {
	incoming := make([]Memory, len(nodes))
	for i := range incoming {
		incoming[i] = make(Memory)
	}

	for i := range nodes {
		if nodes[i].Crashed { // daca e deja mort, nu trimite nimic
			continue
		}

		for _, v := range nodes[i].Neighbours { // altfel, parcurgem vecinii si facem reuniune cu ce am primit
			if i == crashing && rand.Intn(2) == 0 { // da crash in timpul transmiterii
				continue
			}
			for info := range nodes[i].M {
				incoming[v][info] = struct{}{} // initializare vida
			}
		}
	}

	// reuniune
	for i := range nodes {
		if nodes[i].Crashed {
			continue
		}
		for info := range incoming[i] {
			nodes[i].M[info] = struct{}{}
		}
	}

	// marcare crash abia la final
	if crashing != -1 {
		nodes[crashing].Crashed = true
	}
}

func printMemory(m Memory) {
	infos := make([]Info, 0, len(m))
	for info := range m {
		infos = append(infos, info)
	}
	sort.Slice(infos, func(a, b int) bool {
		return infos[a].ID < infos[b].ID
	})
	fmt.Println("Memoria finala: ")
	for _, info := range infos {
		fmt.Printf("(%d, %d) ", info.ID, info.Value)
	}
	fmt.Println()
}

func main() {
	nodes, s, err := readInput(os.Stdin)
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}

	adj := make([][]int, len(nodes))
	for i := range nodes {
		adj[i] = nodes[i].Neighbours
	}
	diam := diametru(adj)
	if diam == -1 {
		fmt.Print("graful nu este tare conex\n")
		return
	}

	rounds := (s+1)*diam + 1
	crashedCount := 0
	for r := 0; r <= rounds; r++ {
		crashing := chooseCrash(nodes, crashedCount, s)
		if crashing != -1 {
			crashedCount++
			fmt.Printf("runda %d: crapa nodul %d\n", r, crashing)
		}
		sendToNeighbours(nodes, crashing)
	}

	fmt.Printf("Diametru: %d\n", diam)
	fmt.Printf("Iteratia la care se opreste algoritmul: %d\n", (s+1)*diam+1)

	// acord: afisam o singura data multimea
	for _, node := range nodes {
		if !node.Crashed {
			printMemory(node.M)
			break
		}
	}
}
