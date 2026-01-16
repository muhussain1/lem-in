package utils

func FilterCollisions(allPaths [][]string) [][]string {
	var best [][]string
	maxLen := 0

	for i := 0; i < len(allPaths); i++ {
		used := map[string]bool{}
		candidate := [][]string{}
		for j := i; j < len(allPaths); j++ {
			valid := true
			for _, room := range allPaths[j][1 : len(allPaths[j])-1] {
				if used[room] {
					valid = false
					break
				}
			}
			if valid {
				candidate = append(candidate, allPaths[j])
				for _, room := range allPaths[j][1 : len(allPaths[j])-1] {
					used[room] = true
				}
			}
		}
		if len(candidate) > maxLen {
			best = candidate
			maxLen = len(candidate)
		}
	}

	return best
}
