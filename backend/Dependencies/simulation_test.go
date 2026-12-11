package Dependencies

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const sampleInput = `3
##start
start 0 0
##end
end 4 0
a 1 0
b 2 0
start-a
a-end
start-b
b-end
`

func TestParseReaderAndStreamSimulation(t *testing.T) {
	graph, input, err := ParseReader(strings.NewReader(sampleInput))
	if err != nil || input != sampleInput {
		t.Fatalf("ParseReader() = %q, %v", input, err)
	}
	paths := [][]*Room{{graph.Rooms["a"]}, {graph.Rooms["b"]}}
	var turns [][]Move
	err = StreamSimulation(graph, paths, func(turn int, moves []Move) error {
		if turn != len(turns)+1 {
			t.Fatalf("turn = %d, expected %d", turn, len(turns)+1)
		}
		turns = append(turns, moves)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]Move{
		{{Ant: 1, From: "start", To: "a"}, {Ant: 2, From: "start", To: "b"}},
		{{Ant: 1, From: "a", To: "end"}, {Ant: 3, From: "start", To: "a"}, {Ant: 2, From: "b", To: "end"}},
		{{Ant: 3, From: "a", To: "end"}},
	}
	if !reflect.DeepEqual(turns, want) {
		t.Fatalf("turns = %#v, want %#v", turns, want)
	}
	encoded, err := json.Marshal(turns[0][0])
	if err != nil || string(encoded) != `{"ant":1,"from":"start","to":"a"}` {
		t.Fatalf("move JSON = %s, %v", encoded, err)
	}
}

func TestParseReaderPreservesNonEmptyInputLines(t *testing.T) {
	input := "  # comment  \n\n 3 \n##start\nstart 0 0\n  \n##end\nend 1 0\nstart-end"
	_, got, err := ParseReader(strings.NewReader(input))
	want := "  # comment  \n 3 \n##start\nstart 0 0\n##end\nend 1 0\nstart-end\n"
	if err != nil || got != want {
		t.Fatalf("ParseReader() input = %q, error = %v; want %q", got, err, want)
	}
}

func TestParseReaderReturnsScannerError(t *testing.T) {
	input := sampleInput + "#" + strings.Repeat("x", 70_000)
	graph, lines, err := ParseReader(strings.NewReader(input))
	if err == nil || graph != nil || lines != "" {
		t.Fatalf("ParseReader() = %v, %q, %v; want scanner error and no result", graph, lines, err)
	}
}

func TestStreamSimulationStopsOnConsumerError(t *testing.T) {
	graph, _, err := ParseReader(strings.NewReader(sampleInput))
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("consumer disconnected")
	calls := 0
	err = StreamSimulation(graph, [][]*Room{{graph.Rooms["a"]}}, func(int, []Move) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Fatalf("error = %v, calls = %d", err, calls)
	}
	if err := StreamSimulation(graph, nil, func(int, []Move) error { return nil }); !errors.Is(err, ErrNoPath) {
		t.Fatalf("no paths: %v", err)
	}
}

func TestStreamSimulationDirectPath(t *testing.T) {
	start, end := &Room{Name: "start"}, &Room{Name: "end"}
	graph := &Graph{NumAnts: 2, Start: start, End: end}
	var turns [][]Move
	err := StreamSimulation(graph, [][]*Room{nil}, func(_ int, moves []Move) error {
		turns = append(turns, moves)
		return nil
	})
	want := [][]Move{{{Ant: 1, From: "start", To: "end"}}, {{Ant: 2, From: "start", To: "end"}}}
	if err != nil || !reflect.DeepEqual(turns, want) {
		t.Fatalf("turns = %#v, error = %v", turns, err)
	}
}

func TestDistributeAntsLargeAndEmpty(t *testing.T) {
	paths := [][]*Room{make([]*Room, 1), make([]*Room, 3)}
	got := DistributeAnts(paths, math.MaxInt64)
	if got[0] != (math.MaxInt64/2)+2 || got[1] != (math.MaxInt64/2)-1 {
		t.Fatalf("large allocation = %v", got)
	}
	if got := DistributeAnts(nil, 100); len(got) != 0 {
		t.Fatalf("empty paths = %v", got)
	}
}
