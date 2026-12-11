package Dependencies

import (
	"fmt"
	"math"
	"strings"
)

type Ant struct {
	ID    int
	Path  []*Room
	Index int
}

// Move describes one ant moving between adjacent rooms during a turn.
type Move struct {
	Ant  int    `json:"ant"`
	From string `json:"from"`
	To   string `json:"to"`
}

// StreamSimulation emits all movements in each turn together. It stops immediately
// if emit returns an error, allowing a disconnected consumer to cancel the run.
// Paths are the intermediate rooms returned by FindOptimalPaths.
func StreamSimulation(graph *Graph, paths [][]*Room, emit func(turn int, moves []Move) error) error {
	if graph == nil || graph.Start == nil || graph.End == nil || emit == nil {
		return ErrInvalidFormat
	}
	if graph.NumAnts <= 0 {
		return ErrInvalidNumAnts
	}
	if len(paths) == 0 {
		return ErrNoPath
	}

	fullPaths := make([][]*Room, len(paths))
	for i, p := range paths {
		fullPaths[i] = make([]*Room, len(p)+1)
		copy(fullPaths[i], p)
		fullPaths[i][len(p)] = graph.End
	}

	antsPerPath := DistributeAnts(fullPaths, int64(graph.NumAnts))
	activeAnts := make([][]*Ant, len(fullPaths))
	nextID, finished := 1, 0

	for turn := 1; finished < graph.NumAnts; turn++ {
		moves := make([]Move, 0)
		for pIdx, path := range fullPaths {
			for _, ant := range activeAnts[pIdx] {
				from := path[ant.Index]
				ant.Index++
				room := path[ant.Index]
				moves = append(moves, Move{Ant: ant.ID, From: from.Name, To: room.Name})
				if room == graph.End {
					finished++
				}
			}

			if antsPerPath[pIdx] > 0 {
				ant := &Ant{ID: nextID, Path: path, Index: 0}
				nextID++
				antsPerPath[pIdx]--
				room := path[0]
				moves = append(moves, Move{Ant: ant.ID, From: graph.Start.Name, To: room.Name})
				if room != graph.End {
					activeAnts[pIdx] = append(activeAnts[pIdx], ant)
				} else {
					finished++
				}
			}

			remaining := activeAnts[pIdx][:0]
			for _, ant := range activeAnts[pIdx] {
				if ant.Index < len(path)-1 {
					remaining = append(remaining, ant)
				}
			}
			activeAnts[pIdx] = remaining
		}
		if err := emit(turn, moves); err != nil {
			return err
		}
	}
	return nil
}

// Simulate preserves the original command-line output format.
func Simulate(graph *Graph, paths [][]*Room, inputLines string) {
	_ = StreamSimulation(graph, paths, func(_ int, moves []Move) error {
		formatted := make([]string, len(moves))
		for i, move := range moves {
			formatted[i] = fmt.Sprintf("L%d-%s", move.Ant, move.To)
		}
		_, err := fmt.Println(strings.Join(formatted, " "))
		return err
	})
}

// DistributeAnts assigns ants to the paths to minimize the number of turns.
// Path lengths include the destination and exclude the start.
func DistributeAnts(paths [][]*Room, numAnts int64) []int64 {
	ants := make([]int64, len(paths))
	if len(paths) == 0 || numAnts <= 0 {
		return ants
	}

	shortest := int64(len(paths[0]))
	for _, path := range paths[1:] {
		if length := int64(len(path)); length < shortest {
			shortest = length
		}
	}
	// A shortest path alone can carry all ants in this many turns.
	high := int64(math.MaxInt64)
	if shortest <= math.MaxInt64-(numAnts-1) {
		high = shortest + numAnts - 1
	}
	low := int64(0)
	for low < high {
		mid := low + (high-low)/2
		remaining := numAnts
		for _, path := range paths {
			length := int64(len(path))
			if mid >= length {
				if mid-length >= remaining-1 {
					remaining = 0
					break
				}
				remaining -= mid - length + 1
			}
		}
		if remaining == 0 {
			high = mid
		} else {
			low = mid + 1
		}
	}

	remaining := numAnts
	for i, path := range paths {
		length := int64(len(path))
		if remaining > 0 && low >= length {
			if low-length >= remaining-1 {
				ants[i] = remaining
			} else {
				ants[i] = low - length + 1
			}
			remaining -= ants[i]
		}
	}
	return ants
}
