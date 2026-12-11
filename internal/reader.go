package internal

import (
	"bufio"
	"log"
	"os"
)

// Reader opens "input.txt" in the current working directory and returns its
// contents as a slice of lines (without trailing newlines).
// Run your solution from inside the day's folder so the file can be found.
// The program exits via log.Fatal if the file cannot be opened.
func Reader() (lines []string) {
	f, err := os.Open("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	// Read the file line by line.
	for scanner.Scan() {
		line := scanner.Text()

		if err != nil {
			log.Fatal(err)
		}
		lines = append(lines, line)
	}
	return lines
}

// SplitBlocks splits lines into groups separated by blank lines, the usual
// layout for inputs that contain several sections. Empty groups are dropped.
func SplitBlocks(lines []string) (blocks [][]string) {
	var block []string
	for _, line := range append(lines, "") {
		if line != "" {
			block = append(block, line)
		} else if len(block) > 0 {
			blocks = append(blocks, block)
			block = nil
		}
	}
	return blocks
}
