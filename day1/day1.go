package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	numberOfZeros, err := countZerosInASequence("day1/sequence.txt", 50)

	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(`Number of zeros: %w`, numberOfZeros)
}

func countZerosInASequence(filePath string, currentNumber int) (int, error) {
	numberOfZeros := 0

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return numberOfZeros, err
	}
	defer file.Close()

	r := bufio.NewReader(file)

	for {
		line, _, err := r.ReadLine()
		if err != nil {
			break
		}
		if len(line) > 0 {
			stringLine := string(line)
			number, err := strconv.Atoi(stringLine[1:])
			if err != nil {
				return numberOfZeros, err
			}
			if strings.HasPrefix(stringLine, "L") {
				currentNumber = currentNumber - number
			} else {
				currentNumber = currentNumber + number
			}
			currentNumber = currentNumber % 100
			if currentNumber > 0 {
				continue
			} else if currentNumber < 0 {
				currentNumber = 100 + currentNumber
			} else {
				numberOfZeros++
			}
		}
	}
	return numberOfZeros, nil
}
