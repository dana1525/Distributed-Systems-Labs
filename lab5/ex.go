// Implementați algoritmul de averaging. Implementarea nu trebuie să aibă o performanță maximă,
// luați în considerare un număr de maxim 50 de roboți. Lista inițială de poziții poate fi citită dintr-
// un fișier. Pe prima linie se află numărul de roboți, iar pe următoarele perechi de numere float64
// care reprezintă coordonatele inițiale ale roboților.

// Exemplu de input:
// 6
// 00
// 10 0
// 20 5
// 20 20
// 5 15
// 0 10

package main

import (
	"fmt"
	"math"
	"os"
)

type Point struct {
	X, Y float64
}

type Robot struct {
	Pos        Point
	NewPos     Point
	Neighbours []int // din Look
}

const RADIUS = 15.0
const EPSILON = 1e-6 // pragul sub care consider ca s-au oprit
const MAX_ITER = 10000

func readPositions(file string) ([]Point, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	var noRobots int
	_, err = fmt.Fscan(f, &noRobots)
	if err != nil {
		return nil, err
	}

	var positions []Point
	for range noRobots {
		var posX, posY float64
		_, err := fmt.Fscan(f, &posX, &posY)
		if err != nil {
			return nil, err
		}
		positions = append(positions, Point{posX, posY})
	}

	return positions, nil
}

func squaredDistance(a, b Point) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

func (r *Robot) Look(robots []Robot, self int) {
	r.Neighbours = r.Neighbours[:0]
	for j := range robots {
		if j != self && squaredDistance(r.Pos, robots[j].Pos) <= RADIUS*RADIUS {
			r.Neighbours = append(r.Neighbours, j)
		}
	}
}

func (r *Robot) Compute(robots []Robot) {
	sumX := r.Pos.X
	sumY := r.Pos.Y

	for _, j := range r.Neighbours {
		sumX += robots[j].Pos.X
		sumY += robots[j].Pos.Y
	}

	k := float64(1 + len(r.Neighbours))
	r.NewPos.X = sumX / k
	r.NewPos.Y = sumY / k
}

// Move - muta robotul si returneaza patratul deplasarii
func (r *Robot) Move() float64 {
	move := squaredDistance(r.Pos, r.NewPos)
	r.Pos = r.NewPos
	return move
}

func printPositions(iter int, robots []Robot) {
	fmt.Printf("Iteratia %d: ", iter)
	for _, r := range robots {
		fmt.Printf("(%.4f, %.4f) ", r.Pos.X, r.Pos.Y)
	}
	fmt.Println()
}

func main() {
	positions, err := readPositions("positions.txt")
	if err != nil {
		fmt.Println("eroare: ", err)
		return
	}

	// creare roboti
	robots := make([]Robot, len(positions))
	for i, p := range positions {
		robots[i].Pos = p
	}

	// ciclu Look-Compute-Move
	for iter := 1; iter <= MAX_ITER; iter++ {
		for i := range robots {
			robots[i].Look(robots, i)
		}

		for i := range robots {
			robots[i].Compute(robots)
		}

		maxMove := 0.0
		for i := range robots {
			maxMove = math.Max(maxMove, robots[i].Move())
		}

		printPositions(iter, robots)

		if maxMove < EPSILON*EPSILON {
			break
		}
	}
}
