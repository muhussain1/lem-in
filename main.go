package main

import (
	"fmt"
	"os"
	"strings"

	"lem-in/utils"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("ERROR: Please add a file to test the program")
		return
	}

	file, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: Unable to read file", err)
		return
	}

	data := string(file)
	lines := ReadLines(data)

	antCount, start, end, graph := utils.MakeFarm(lines)
	if antCount <= 0 || start == "" || end == "" {
		fmt.Println("ERROR: Invalid data format/missing start/end room")
		return
	}

	if antCount >= 5000{
				fmt.Println("ERROR: too many ants")
				return
	}

	if len(graph) == 0 {
		fmt.Println("ERROR: there are no rooms/tunnels")
		return
	}

	paths := utils.Bfs(graph, start, end)
	if len(paths) == 0 {
		fmt.Println("ERROR:no path between the start and end")
		return
	}

	paths = utils.FilterCollisions(paths)

	utils.SimulateAnts(antCount, paths, end)
}

func ReadLines(data string) []string {
	data = strings.ReplaceAll(data, "\r\n", "\n")
	return strings.Split(strings.TrimSpace(data), "\n")
}