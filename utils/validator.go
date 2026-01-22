package utils

import "errors"

func ValidateFarm(numAnts int, start, end string, colony map[string][]string) error {
	if numAnts <= 0 {
		return errors.New("invalid number of ants")
	}
	
	if numAnts >= 5000 {
		return errors.New("too many ants")
	}
	
	if start == "" || end == "" {
		return errors.New("missing start or end room")
	}
	
	if len(colony) == 0 {
		return errors.New("no rooms or tunnels found")
	}
	
	return nil
}