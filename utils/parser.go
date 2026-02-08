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
	seenCoordinates := make(map[string]bool)
	seenTunnels := make(map[string]bool)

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
			if !processTunnel(line, colony, seenTunnels) {
				return 0, "", "", nil
			}
		} else {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				roomName := fields[0]
				x := fields[1]
				y := fields[2]

				if seenRooms[roomName] {
					return 0, "", "", nil
				}
				seenRooms[roomName] = true

				coordKey := x + "," + y
				if seenCoordinates[coordKey] {
					return 0, "", "", nil
				}
				seenCoordinates[coordKey] = true

				if nextRoomType == "start" {
					startRoom = roomName
					startFound = true
					nextRoomType = ""
				} else if nextRoomType == "end" {
					endRoom = roomName
					endFound = true
					nextRoomType = ""
				}
			} else if len(fields) > 0 {
				if nextRoomType == "start" || nextRoomType == "end" {
					return 0, "", "", nil
				}
			}
		}
	}
	return numAnts, startRoom, endRoom, colony
}

func processTunnel(line string, colony map[string][]string, seenTunnels map[string]bool) bool {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return true
	}
	roomA, roomB := parts[0], parts[1]

	var tunnelKey string
	if roomA < roomB {
		tunnelKey = roomA + "-" + roomB
	} else {
		tunnelKey = roomB + "-" + roomA
	}

	// Check if tunnel already exists
	if seenTunnels[tunnelKey] {
		return false // Duplicate tunnel
	}
	seenTunnels[tunnelKey] = true

	if !roomExists(colony[roomA], roomB) {
		colony[roomA] = append(colony[roomA], roomB)
	}
	if !roomExists(colony[roomB], roomA) {
		colony[roomB] = append(colony[roomB], roomA)
	}

	return true
}

func roomExists(rooms []string, target string) bool {
	for _, room := range rooms {
		if room == target {
			return true
		}
	}
	return false
}
