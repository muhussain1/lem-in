package utils

import (
	"fmt"
	"strings"
)

func RunSimulation(antCount int, routes [][]string, destination string) {
	antProgress := make([]int, antCount)
	antRoutes := make([]int, antCount)
	
	for i := range antRoutes {
		antRoutes[i] = -1
	}

	routeLoad := make([]int, len(routes))
	
	allAntsFinished := false

	for !allAntsFinished {
		allAntsFinished = true
		var turnMoves []string
		roomsOccupied := make(map[string]bool)

		for antID := 0; antID < antCount; antID++ {
			if antRoutes[antID] != -1 && antProgress[antID] >= len(routes[antRoutes[antID]])-1 {
				continue
			}

			if antRoutes[antID] == -1 {
				routeIdx := selectBestRoute(routes, routeLoad)
				antRoutes[antID] = routeIdx
				routeLoad[routeIdx]++
			}

			routeIdx := antRoutes[antID]
			currentRoute := routes[routeIdx]
			currentPos := antProgress[antID]

			if currentPos >= len(currentRoute)-1 {
				continue
			}

			nextRoom := currentRoute[currentPos+1]
			
			if nextRoom != destination && roomsOccupied[nextRoom] {
				continue
			}

			antProgress[antID]++
			if nextRoom != destination {
				roomsOccupied[nextRoom] = true
			}

			moveNotation := fmt.Sprintf("L%d-%s", antID+1, nextRoom)
			turnMoves = append(turnMoves, moveNotation)
			allAntsFinished = false
		}

		if len(turnMoves) > 0 {
			fmt.Println(strings.Join(turnMoves, " "))
		}
	}
}

func selectBestRoute(routes [][]string, routeLoad []int) int {
	bestIdx := 0
	bestCost := len(routes[0]) + routeLoad[0]

	for i := 1; i < len(routes); i++ {
		cost := len(routes[i]) + routeLoad[i]
		if cost < bestCost {
			bestCost = cost
			bestIdx = i
		}
	}

	return bestIdx
}