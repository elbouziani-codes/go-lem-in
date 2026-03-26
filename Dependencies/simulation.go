package Dependencies

import (
	"fmt"
	"strings"
)

type Ant struct {
	ID    int
	Path  []*Room
	Index int 
}

func Simulate(graph *Graph, paths [][]*Room, inputLines string) {
	fullPaths := make([][]*Room, len(paths))
	for i, p := range paths {
		fullPaths[i] = append(p, graph.End)
	}

	antsPerPath := DistributeAnts(fullPaths, int64(graph.NumAnts))

	activeAnts := make([][]*Ant, len(fullPaths))
	var nextID int64 = 1
	var finished int64 = 0

	for finished < int64(graph.NumAnts) {
		var moves []string

		for pIdx, path := range fullPaths {

			for _, ant := range activeAnts[pIdx] {
				ant.Index++
				if ant.Index >= len(path) {
					continue
				}

				room := path[ant.Index]
				moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, room.Name))

				if room == graph.End {
					finished++
				}
			}

			if antsPerPath[pIdx] > 0 {
				ant := &Ant{
					ID:    int(nextID),
					Path:  path,
					Index: -1,
				}
				nextID++
				antsPerPath[pIdx]--

				ant.Index++
				room := path[ant.Index]
				moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, room.Name))

				if room != graph.End {
					activeAnts[pIdx] = append(activeAnts[pIdx], ant)
				} else {
					finished++
				}
			}

			tmp := activeAnts[pIdx][:0]
			for _, ant := range activeAnts[pIdx] {
				if ant.Index < len(path)-1 {
					tmp = append(tmp, ant)
				}
			}
			activeAnts[pIdx] = tmp
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}
	}
}

func DistributeAnts(paths [][]*Room, numAnts int64) []int64 {
	n := len(paths)
	ants := make([]int64, n)

	lengths := make([]int64, n)
	for i := 0; i < n; i++ {
		lengths[i] = int64(len(paths[i]))
	}

	var T int64
	for {
		var sum int64
		for i := 0; i < n; i++ {
			if T >= lengths[i] {
				sum += T - lengths[i] + 1
			}
		}
		if sum >= numAnts {
			break
		}
		T++
	}

	remaining := numAnts
	for i := 0; i < n && remaining > 0; i++ {
		if T >= lengths[i] {
			ants[i] = T - lengths[i] + 1
			if ants[i] > remaining {
				ants[i] = remaining
			}
			remaining -= ants[i]
		}
	}

	return ants
}