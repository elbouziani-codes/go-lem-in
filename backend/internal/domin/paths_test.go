package domin

import (
	"errors"
	"reflect"
	"testing"

	deps "lem-in/backend/Dependencies"
)

const choiceMap = `1
##start
start 0 0
##end
end 5 0
a 1 0
b 2 0
c 3 0
z 1 1
start-z
z-end
start-a
a-b
b-c
c-end
`

func TestAlgorithmRoutes(t *testing.T) {
	for _, tc := range []struct {
		algorithm string
		want      []string
	}{
		{"bfs", []string{"z", "end"}},
		{"dfs", []string{"a", "b", "c", "end"}},
	} {
		t.Run(tc.algorithm, func(t *testing.T) {
			sim, err := PrepareWithAlgorithm(choiceMap, tc.algorithm)
			if err != nil {
				t.Fatal(err)
			}
			var route []string
			if err := sim.Run(func(_ int, moves []Move) error {
				for _, move := range moves {
					route = append(route, move.To)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(route, tc.want) {
				t.Fatalf("route = %v, want %v", route, tc.want)
			}
		})
	}
}

func TestAlgorithmErrors(t *testing.T) {
	if _, err := PrepareWithAlgorithm(testMap, "unknown"); err == nil {
		t.Fatal("unknown algorithm was accepted")
	}
	for _, algorithm := range []string{"", "optimal", "bfs", "dfs"} {
		_, err := PrepareWithAlgorithm("1\n##start\nstart 0 0\n##end\nend 1 0\n", algorithm)
		if !errors.Is(err, deps.ErrNoPath) {
			t.Errorf("%q: expected no path, got %v", algorithm, err)
		}
	}
}

func TestDefaultKeepsOptimalMultiPath(t *testing.T) {
	input := "4\n##start\nstart 0 0\n##end\nend 2 0\na 1 0\nb 1 1\nstart-a\na-end\nstart-b\nb-end\n"
	for _, algorithm := range []string{"", "optimal"} {
		sim, err := PrepareWithAlgorithm(input, algorithm)
		if err != nil {
			t.Fatal(err)
		}
		turns := 0
		if err := sim.Run(func(turn int, _ []Move) error { turns = turn; return nil }); err != nil {
			t.Fatal(err)
		}
		if turns != 3 {
			t.Errorf("%q: got %d turns, want 3", algorithm, turns)
		}
	}
}

func TestAlgorithmDirectLink(t *testing.T) {
	input := "2\n##start\nstart 0 0\n##end\nend 1 0\nstart-end\n"
	for _, algorithm := range []string{"bfs", "dfs"} {
		sim, err := PrepareWithAlgorithm(input, algorithm)
		if err != nil {
			t.Fatal(err)
		}
		arrivals := 0
		if err := sim.Run(func(_ int, moves []Move) error {
			for _, move := range moves {
				if move.From != "start" || move.To != "end" {
					t.Errorf("unexpected move: %+v", move)
				}
				arrivals++
			}
			return nil
		}); err != nil || arrivals != 2 {
			t.Errorf("%q: arrivals=%d, error=%v", algorithm, arrivals, err)
		}
	}
}
