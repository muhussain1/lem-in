package utils

import "sort"

func Bfs(graph map[string][]string, start, end string) [][]string {
	var result [][]string
	paths := [][]string{{start}}

	for len(paths) > 0 {
		path := paths[0]
		paths = paths[1:]
		now := path[len(path)-1]

		if now == end {
			result = append(result, path)
		}

		for _, neighbor := range graph[now] {
			if !Contains(path, neighbor) {
				newPath := append([]string{}, path...)
				newPath = append(newPath, neighbor)
				paths = append(paths, newPath)
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return len(result[i]) < len(result[j])
	})

	return result
}
