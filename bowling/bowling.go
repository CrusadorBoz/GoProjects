package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("scores.txt")
	if err != nil {
		fmt.Println("Error opening scores.txt:", err)
		return
	}
	defer file.Close()

	// One slice of rolls per line of the file: frames[0] is frame 1.
	var frames [][]int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var rolls []int
		for _, p := range strings.Fields(scanner.Text()) {
			n, _ := strconv.Atoi(p)
			rolls = append(rolls, n)
		}
		if len(rolls) > 0 {
			frames = append(frames, rolls)
		}
	}

	for i, rolls := range frames {
		kind := "open"
		if rolls[0]+rolls[1] == 10 {
			kind = "spare"
		} else if rolls[0] == 10 {
			kind = "strike"
		}
		fmt.Printf("Frame %2d: %-10s %s\n", i+1, fmt.Sprint(rolls), kind)
	}
}
