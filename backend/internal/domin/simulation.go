// Package domin coordinates validation and execution of lem-in simulations.
package domin

import (
	"fmt"
	"sort"
	"strings"

	deps "lem-in/backend/Dependencies"
)

const (
	maxMapBytes = 256 << 10
	maxLines    = 5000
	maxRooms    = 1000
	maxAnts     = 10000
)

// Simulation holds the parsed map and paths for one independent run.
type Simulation struct {
	graph *deps.Graph
	paths [][]*deps.Room
}

// Map describes the initial state of a simulation.
type Map struct {
	Ants  int
	Start string
	End   string
	Rooms []Room
	Links []Link
}

type Room struct {
	Name string
	X    int
	Y    int
}

type Link struct {
	From string
	To   string
}

// Move describes one ant's movement during a turn.
type Move struct {
	Ant  int
	From string
	To   string
}

// Prepare validates a map and finds paths before any simulation events are emitted.
func Prepare(input string) (*Simulation, error) {
	return PrepareWithAlgorithm(input, "")
}

// PrepareWithAlgorithm chooses how to find routes. An empty algorithm uses the
// existing optimal multi-path solver; BFS and DFS each select a single path.
func PrepareWithAlgorithm(input, algorithm string) (*Simulation, error) {
	if algorithm != "" && algorithm != "optimal" && algorithm != "bfs" && algorithm != "dfs" {
		return nil, fmt.Errorf("unknown algorithm %q (choose optimal, bfs, or dfs)", algorithm)
	}
	lines := strings.Count(input, "\n")
	if !strings.HasSuffix(input, "\n") {
		lines++
	}
	if len(input) == 0 || len(input) > maxMapBytes || lines > maxLines {
		return nil, fmt.Errorf("map must be non-empty and at most %d bytes and %d lines", maxMapBytes, maxLines)
	}

	graph, _, err := deps.ParseReader(strings.NewReader(input))
	if err != nil {
		return nil, err
	}
	if graph.NumAnts > maxAnts || len(graph.Rooms) > maxRooms {
		return nil, fmt.Errorf("map exceeds the limit of %d ants or %d rooms", maxAnts, maxRooms)
	}
	var paths [][]*deps.Room
	if algorithm == "bfs" || algorithm == "dfs" {
		paths, err = findPath(graph, algorithm)
	} else {
		paths, err = deps.FindOptimalPaths(graph)
	}
	if err != nil {
		return nil, err
	}
	return &Simulation{graph: graph, paths: paths}, nil
}

// Map returns an independent snapshot of the initial state.
func (s *Simulation) Map() Map {
	graph := s.graph
	snapshot := Map{
		Ants: graph.NumAnts, Start: graph.Start.Name, End: graph.End.Name,
		Rooms: make([]Room, 0, len(graph.Rooms)), Links: make([]Link, 0),
	}
	for _, room := range graph.Rooms {
		snapshot.Rooms = append(snapshot.Rooms, Room{Name: room.Name, X: room.X, Y: room.Y})
	}
	sort.Slice(snapshot.Rooms, func(i, j int) bool { return snapshot.Rooms[i].Name < snapshot.Rooms[j].Name })
	for from, neighbors := range graph.Edges {
		for _, to := range neighbors {
			if from < to {
				snapshot.Links = append(snapshot.Links, Link{From: from, To: to})
			}
		}
	}
	sort.Slice(snapshot.Links, func(i, j int) bool {
		if snapshot.Links[i].From != snapshot.Links[j].From {
			return snapshot.Links[i].From < snapshot.Links[j].From
		}
		return snapshot.Links[i].To < snapshot.Links[j].To
	})
	return snapshot
}

// Run emits all movements in each turn. An emit error stops the simulation.
func (s *Simulation) Run(emit func(turn int, moves []Move) error) error {
	if emit == nil {
		return deps.ErrInvalidFormat
	}
	return deps.StreamSimulation(s.graph, s.paths, func(turn int, moves []deps.Move) error {
		domainMoves := make([]Move, len(moves))
		for i, move := range moves {
			domainMoves[i] = Move{Ant: move.Ant, From: move.From, To: move.To}
		}
		return emit(turn, domainMoves)
	})
}
