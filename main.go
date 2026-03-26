package main

import (
	"fmt"
	"os"

	"lem-in/Dependencies"
	
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}

	filename := os.Args[1]

	graph, inputLines, err := Dependencies.ParseInput(filename)
	if err != nil {
		Dependencies.PrintError()
		return
	}

	bestPaths, err := Dependencies.FindOptimalPaths(graph)
	if err != nil {
		Dependencies.PrintError()
		return
	}
	fmt.Println(inputLines)
	Dependencies.Simulate(graph, bestPaths, inputLines)
}
