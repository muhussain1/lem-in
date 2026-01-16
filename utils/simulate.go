package utils

import (
	"fmt"
	"strings"
)

func SimulateAnts(antCount int, paths [][]string, end string) {
	positions := make([]int, antCount)
	antPathIndices := make([]int, antCount)
	for i := range antPathIndices {
		antPathIndices[i] = -1
	}

	pathUsage := make([]int, len(paths))
	done := false

	for !done {
		done = true
		moves := []string{}
		occupied := map[string]bool{}

		for i := 0; i < antCount; i++ {
			if antPathIndices[i] != -1 && positions[i] >= len(paths[antPathIndices[i]])-1 {
				continue
			}

			if antPathIndices[i] == -1 {
				bestIdx := 0
				bestCost := len(paths[0]) + pathUsage[0]

				for j := 1; j < len(paths); j++ {
					cost := len(paths[j]) + pathUsage[j]
					if cost < bestCost {
						bestCost = cost
						bestIdx = j
					}
				}

				antPathIndices[i] = bestIdx
				pathUsage[bestIdx]++
			}

			pathIdx := antPathIndices[i]
			path := paths[pathIdx]
			pos := positions[i]

			if pos >= len(path)-1 {
				continue
			}

			nextRoom := path[pos+1]
			if nextRoom != end && occupied[nextRoom] {
				continue
			}

			positions[i]++
			if nextRoom != end {
				occupied[nextRoom] = true
			}

			moves = append(moves, fmt.Sprintf("L%d-%s", i+1, nextRoom))
			done = false
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}
	}
}
