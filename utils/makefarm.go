package utils

import (
	"strconv"
	"strings"
)

func MakeFarm(lines []string) (int, string, string, map[string][]string) {
	antCount, _ := strconv.Atoi(lines[0])
	start, end := "", ""
	graph := make(map[string][]string)
	mode := ""

	for i := 1; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "L") {
			continue
		}
		if line == "##start" {
			mode = "start"
			continue
		}
		if line == "##end" {
			mode = "end"
			continue
		}

		if strings.Contains(line, "-") {
			parts := strings.Split(line, "-")
			a, b := parts[0], parts[1]
			if !Contains(graph[a], b) {
				graph[a] = append(graph[a], b)
			}
			if !Contains(graph[b], a) {
				graph[b] = append(graph[b], a)
			}
		} else {
			name := strings.Split(line, " ")[0]
			if mode == "start" {
				start = name
				mode = ""
			} else if mode == "end" {
				end = name
				mode = ""
			}
		}
	}
	return antCount, start, end, graph
}


