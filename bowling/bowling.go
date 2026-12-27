package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("score.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	frames, err := readFrames(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := validateFrames(frames); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	allRolls := make([]int, 0)
	for _, frame := range frames {
		allRolls = append(allRolls, frame...)
	}

	rollIndex := 0
	total := 0
	for frameIndex, frame := range frames {
		frameScore := 0
		switch {
		case frameIndex == 9:
			for _, pins := range frame {
				frameScore += pins
			}
		case frame[0] == 10:
			frameScore = 10 + allRolls[rollIndex+1] + allRolls[rollIndex+2]
		case frame[0]+frame[1] == 10:
			frameScore = 10 + allRolls[rollIndex+2]
		default:
			frameScore = frame[0] + frame[1]
		}

		total += frameScore
		fmt.Printf("Frame %d: %d (total: %d)\n", frameIndex+1, frameScore, total)
		rollIndex += len(frame)
	}
}

func readFrames(file *os.File) ([][]int, error) {
	var frames [][]int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			return nil, fmt.Errorf("frame %d is empty", len(frames)+1)
		}

		frame := make([]int, len(fields))
		for i, field := range fields {
			pins, err := strconv.Atoi(field)
			if err != nil || pins < 0 || pins > 10 {
				return nil, fmt.Errorf("frame %d has invalid pin count %q", len(frames)+1, field)
			}
			frame[i] = pins
		}
		frames = append(frames, frame)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return frames, nil
}

func validateFrames(frames [][]int) error {
	if len(frames) != 10 {
		return fmt.Errorf("expected 10 frames, got %d", len(frames))
	}

	for i, frame := range frames[:9] {
		if len(frame) == 1 && frame[0] == 10 {
			continue
		}
		if len(frame) != 2 || frame[0]+frame[1] > 10 {
			return fmt.Errorf("frame %d must be a strike or two rolls totaling at most 10", i+1)
		}
	}

	tenth := frames[9]
	if len(tenth) == 2 && tenth[0]+tenth[1] < 10 {
		return nil
	}
	if len(tenth) == 3 && (tenth[0] == 10 || tenth[0]+tenth[1] == 10) {
		return nil
	}
	return fmt.Errorf("frame 10 needs two rolls if open, or a bonus roll after a strike or spare")
}
