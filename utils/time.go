package utils

import "time"

func GetCurrentTime(location string) time.Time {
	loc, err := time.LoadLocation(location)
	if err != nil {
		return time.Now().UTC()
	}

	return time.Now().In(loc)
}
