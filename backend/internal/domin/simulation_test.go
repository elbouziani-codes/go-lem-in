package domin

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const testMap = "2\n##start\nstart 0 0\n##end\nend 2 0\na 1 0\nstart-a\na-end\n"

func TestPrepareAndRun(t *testing.T) {
	sim, err := Prepare(testMap)
	if err != nil {
		t.Fatal(err)
	}
	if sim.Map().Ants != 2 || sim.Map().Start != "start" {
		t.Fatal("incorrect map")
	}
	turns := 0
	arrivals := 0
	err = sim.Run(func(turn int, moves []Move) error {
		if turn != turns+1 {
			t.Fatalf("got turn %d after %d", turn, turns)
		}
		turns = turn
		for _, move := range moves {
			if move.To == "end" {
				arrivals++
			}
		}
		return nil
	})
	if err != nil || turns != 3 || arrivals != 2 {
		t.Fatalf("run: turns=%d arrivals=%d error=%v", turns, arrivals, err)
	}
}

func TestPrepareRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		"",
		strings.Repeat("x", maxMapBytes+1),
		strings.Repeat("#\n", maxLines+1),
		strings.Replace(testMap, "2\n", "10001\n", 1),
		strings.Replace(testMap, "a-end\n", "", 1),
	} {
		if _, err := Prepare(input); err == nil {
			t.Fatal("expected input rejection")
		}
	}
}

func TestRunPropagatesEmitError(t *testing.T) {
	sim, err := Prepare(testMap)
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("stop")
	calls := 0
	err = sim.Run(func(_ int, _ []Move) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Fatalf("error=%v calls=%d", err, calls)
	}
}

func TestMapIsIndependentAndSorted(t *testing.T) {
	sim, err := Prepare(testMap)
	if err != nil {
		t.Fatal(err)
	}
	want := Map{
		Ants: 2, Start: "start", End: "end",
		Rooms: []Room{{"a", 1, 0}, {"end", 2, 0}, {"start", 0, 0}},
		Links: []Link{{"a", "end"}, {"a", "start"}},
	}
	snapshot := sim.Map()
	if !reflect.DeepEqual(snapshot, want) {
		t.Fatalf("map = %#v, want %#v", snapshot, want)
	}
	snapshot.Rooms[0].Name = "changed"
	snapshot.Links[0].To = "changed"
	if got := sim.Map(); !reflect.DeepEqual(got, want) {
		t.Fatalf("snapshot mutation changed map: %#v", got)
	}
	var arrivals int
	if err := sim.Run(func(_ int, moves []Move) error {
		for _, move := range moves {
			if move.To == "end" {
				arrivals++
			}
		}
		return nil
	}); err != nil || arrivals != want.Ants {
		t.Fatalf("run after snapshot mutation: arrivals=%d error=%v", arrivals, err)
	}
}
