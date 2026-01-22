package utils

func SelectOptimalPaths(allPaths [][]string) [][]string {
	var bestCombination [][]string
	maxPathCount := 0

	for startIdx := 0; startIdx < len(allPaths); startIdx++ {
		usedRooms := make(map[string]bool)
		currentCombination := [][]string{}

		for pathIdx := startIdx; pathIdx < len(allPaths); pathIdx++ {
			path := allPaths[pathIdx]
			
			if isPathValid(path, usedRooms) {
				currentCombination = append(currentCombination, path)
				markRoomsAsUsed(path, usedRooms)
			}
		}

		if len(currentCombination) > maxPathCount {
			bestCombination = currentCombination
			maxPathCount = len(currentCombination)
		}
	}

	return bestCombination
}

func isPathValid(path []string, usedRooms map[string]bool) bool {
	for i := 1; i < len(path)-1; i++ {
		if usedRooms[path[i]] {
			return false
		}
	}
	return true
}

func markRoomsAsUsed(path []string, usedRooms map[string]bool) {
	for i := 1; i < len(path)-1; i++ {
		usedRooms[path[i]] = true
	}
}