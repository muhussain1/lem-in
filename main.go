package main

import (
	"fmt"
	"os"
	"strings"

	"lem-in/utils"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	fileData := string(content)
	fileData = strings.ReplaceAll(fileData, "\r\n", "\n")
	inputLines := strings.Split(strings.TrimSpace(fileData), "\n")

	numAnts, startRoom, endRoom, colony := utils.ParseFarmData(inputLines)
	
	if err := utils.ValidateFarm(numAnts, startRoom, endRoom, colony); err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	allRoutes := utils.FindAllPaths(colony, startRoom, endRoom)
	if len(allRoutes) == 0 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	optimalRoutes := utils.SelectOptimalPaths(allRoutes)

	utils.RunSimulation(numAnts, optimalRoutes, endRoom)
}