package domin

import (
	"sort"

	deps "lem-in/backend/Dependencies"
)

// findPath returns one route without the start or end, as required by the simulator.
func findPath(graph *deps.Graph, algorithm string) ([][]*deps.Room, error) {
	neighbors := make(map[string][]string, len(graph.Edges))
	for room, links := range graph.Edges {
		neighbors[room] = append([]string(nil), links...)
		sort.Strings(neighbors[room])
	}

	start, end := graph.Start.Name, graph.End.Name
	visited := map[string]bool{start: true}
	parent := make(map[string]string, len(graph.Rooms))
	if algorithm == "bfs" {
		queue := []string{start}
		for i := 0; i < len(queue) && !visited[end]; i++ {
			for _, next := range neighbors[queue[i]] {
				if !visited[next] {
					visited[next] = true
					parent[next] = queue[i]
					queue = append(queue, next)
				}
			}
		}
	} else {
		var visit func(string) bool
		visit = func(room string) bool {
			if room == end {
				return true
			}
			for _, next := range neighbors[room] {
				if !visited[next] {
					visited[next] = true
					parent[next] = room
					if visit(next) {
						return true
					}
				}
			}
			return false
		}
		visit(start)
	}
	if !visited[end] {
		return nil, deps.ErrNoPath
	}

	path := make([]*deps.Room, 0)
	for room := parent[end]; room != start; room = parent[room] {
		path = append(path, graph.Rooms[room])
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return [][]*deps.Room{path}, nil
}
