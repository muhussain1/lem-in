package utils

import "sort"

func FindAllPaths(colony map[string][]string, start, end string) [][]string {
	var completedPaths [][]string
	queue := [][]string{{start}}

	for len(queue) > 0 {
		currentPath := queue[0]
		queue = queue[1:]
		
		currentRoom := currentPath[len(currentPath)-1]

		if currentRoom == end {
			completedPaths = append(completedPaths, currentPath)
			continue
		}

		for _, nextRoom := range colony[currentRoom] {
			if roomExists(currentPath, nextRoom) {
				continue
			}

			newPath := make([]string, len(currentPath))
			copy(newPath, currentPath)
			newPath = append(newPath, nextRoom)
			
			queue = append(queue, newPath)
		}
	}

	sort.Slice(completedPaths, func(i, j int) bool {
		return len(completedPaths[i]) < len(completedPaths[j])
	})

	return completedPaths
}