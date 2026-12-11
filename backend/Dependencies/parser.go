package Dependencies

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ParseInput reads the provided file and builds the Graph, returning an error if the format is invalid.
func ParseInput(filename string) (*Graph, string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, "", fmt.Errorf("could not open file: %w", err)
	}
	defer file.Close()
	return ParseReader(file)
}

// ParseReader parses a colony from a stream without requiring a file on disk.
func ParseReader(input io.Reader) (*Graph, string, error) {
	scanner := bufio.NewScanner(input)
	graph := NewGraph()

	var inputLines strings.Builder

	step := 0 // 0: expected ants, 1: matching rooms, 2: matching links
	isStartNext := false
	isEndNext := false

	for scanner.Scan() {
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			continue
		}

		inputLines.WriteString(line)
		inputLines.WriteByte('\n')

		// Handle comments and commands
		if strings.HasPrefix(trimmedLine, "#") {
			if trimmedLine == "##start" {
				if step == 2 || isStartNext || isEndNext {
					return nil, "", ErrInvalidFormat // Coordinates cannot come after links
				}
				isStartNext = true
			} else if trimmedLine == "##end" {
				if step == 2 || isEndNext || isStartNext {
					return nil, "", ErrInvalidFormat
				}
				isEndNext = true
			} else if strings.HasPrefix(trimmedLine, "##") {
				// unknown command, must be ignored per spec
			}
			// normal comment, ignore
			continue
		}

		// Parse based on the current expected step
		switch step {
		case 0:
			// Expecting number of ants
			ants, err := strconv.Atoi(trimmedLine)
			if err != nil || ants <= 0 {
				return nil, "", ErrInvalidNumAnts
			}
			graph.NumAnts = ants
			step = 1
		case 1:
			// Expecting a room or transition to a link
			if strings.Contains(trimmedLine, "-") && !strings.Contains(trimmedLine, " ") {
				// Transition to links
				step = 2
				err := parseLink(graph, trimmedLine)
				if err != nil {
					return nil, "", err
				}
			} else {
				// Parse room
				if strings.Contains(trimmedLine, "-") {
					return nil, "", ErrInvalidFormat
				}
				err := parseRoom(graph, trimmedLine, isStartNext, isEndNext)
				if err != nil {
					return nil, "", err
				}
				isStartNext = false
				isEndNext = false
			}
		case 2:
			// Expecting a link
			err := parseLink(graph, trimmedLine)
			if err != nil {
				return nil, "", err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, "", err
	}

	if graph.Start == nil {
		return nil, "", ErrMissingStart
	}
	if graph.End == nil {
		return nil, "", ErrMissingEnd
	}

	return graph, inputLines.String(), nil
}

func parseRoom(graph *Graph, line string, isStart, isEnd bool) error {
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return ErrInvalidFormat
	}

	name := parts[0]
	if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		return ErrInvalidFormat
	}

	x, errX := strconv.Atoi(parts[1])
	y, errY := strconv.Atoi(parts[2])
	if errX != nil || errY != nil {
		return ErrInvalidCoordinates
	}

	room := &Room{Name: name, X: x, Y: y}

	if !graph.AddRoom(room) {
		return ErrDuplicateRoom
	}

	if isStart {
		if graph.Start != nil {
			return ErrInvalidFormat // Double ##start
		}
		graph.Start = room
	} else if isEnd {
		if graph.End != nil {
			return ErrInvalidFormat // Double ##end
		}
		graph.End = room
	}

	return nil
}

func parseLink(graph *Graph, line string) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return ErrInvalidFormat
	}

	room1 := parts[0]
	room2 := parts[1]

	return graph.AddLink(room1, room2)
}
