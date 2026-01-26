package utils

import (
	"strconv"
	"strings"
)

func ParseFarmData(lines []string) (int, string, string, map[string][]string) {
	numAnts, _ := strconv.Atoi(lines[0])
	
	var startRoom, endRoom string
	colony := make(map[string][]string)
	nextRoomType := ""
	startFound := false
	endFound := false
	seenRooms := make(map[string]bool)

	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		
		if line == "##start" {
			if startFound {
				return 0, "", "", nil  
			}
			nextRoomType = "start"
			continue
		}
		if line == "##end" {
			if endFound {
				return 0, "", "", nil  
			}
			nextRoomType = "end"
			continue
		}
		
		if line == "" || (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) {
			continue
		}
		
		if strings.HasPrefix(line, "L") {
			continue
		}

		if strings.Contains(line, "-") {
			processTunnel(line, colony)
		} else {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				roomName := fields[0]
				
				
				if seenRooms[roomName] {
					return 0, "", "", nil  
				}
				seenRooms[roomName] = true
				
				if nextRoomType == "start" {
					startRoom = roomName
					startFound = true
					nextRoomType = ""
				} else if nextRoomType == "end" {
					endRoom = roomName
					endFound = true
					nextRoomType = ""
				}
			}
		}
	}

	return numAnts, startRoom, endRoom, colony
}

func processTunnel(line string, colony map[string][]string) {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return
	}
	
	roomA, roomB := parts[0], parts[1]
	
	if !roomExists(colony[roomA], roomB) {
		colony[roomA] = append(colony[roomA], roomB)
	}
	
	if !roomExists(colony[roomB], roomA) {
		colony[roomB] = append(colony[roomB], roomA)
	}
}

func roomExists(rooms []string, target string) bool {
	for _, room := range rooms {
		if room == target {
			return true
		}
	}
	return false
}