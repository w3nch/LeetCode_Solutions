// Basic:
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func furthestDistanceFromOrigin(moves string) int {
	left, right, blank := 0, 0, 0
	for _, v := range moves {
		if v == 'R' {
			right++
		} else if v == 'L' {
			left++
		} else {
			blank++
		}
	}
	return abs(left-right) + blank

}

// Improved:
import (
	"strings"
)

func furthestDistanceFromOrigin(moves string) int {
	left := strings.Count(moves, "L")
	right := strings.Count(moves, "R")
	blank := strings.Count(moves, "_")
	return abs(left - right) + blank
}
