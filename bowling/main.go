package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	path := "score.txt"
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go [score-file]")
		os.Exit(1)
	}
	if len(os.Args) == 2 {
		path = os.Args[1]
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	frameNumber := 0
	for scanner.Scan() {
		frameNumber++
		rolls, err := parseRolls(scanner.Text())
		if err != nil {
			fmt.Fprintf(os.Stderr, "frame %d: %v\n", frameNumber, err)
			os.Exit(1)
		}
		if err := validateFrame(frameNumber, rolls); err != nil {
			fmt.Fprintf(os.Stderr, "frame %d: %v\n", frameNumber, err)
			os.Exit(1)
		}

		kind := "open frame"
		if rolls[0] == 10 {
			kind = "strike"
		} else if len(rolls) >= 2 && rolls[0]+rolls[1] == 10 {
			kind = "spare"
		}
		fmt.Printf("Frame %d: %v - %s\n", frameNumber, rolls, kind)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if frameNumber != 10 {
		fmt.Fprintf(os.Stderr, "expected 10 frames, got %d\n", frameNumber)
		os.Exit(1)
	}
}

func parseRolls(line string) ([]int, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty frame")
	}

	rolls := make([]int, len(fields))
	for i, field := range fields {
		pins, err := strconv.Atoi(field)
		if err != nil || pins < 0 || pins > 10 {
			return nil, fmt.Errorf("invalid pin count %q", field)
		}
		rolls[i] = pins
	}
	return rolls, nil
}

func validateFrame(frameNumber int, rolls []int) error {
	if frameNumber < 10 {
		if len(rolls) == 1 && rolls[0] == 10 {
			return nil
		}
		if len(rolls) != 2 || rolls[0]+rolls[1] > 10 {
			return fmt.Errorf("expected a strike or two rolls totaling at most 10")
		}
		return nil
	}

	if len(rolls) == 2 && rolls[0]+rolls[1] < 10 {
		return nil
	}
	if len(rolls) == 3 && (rolls[0] == 10 || rolls[0]+rolls[1] == 10) {
		return nil
	}
	return fmt.Errorf("tenth frame needs two rolls if open, or a bonus roll after a strike or spare")
}
