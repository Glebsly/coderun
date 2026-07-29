package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	lineRunes := []rune(scanner.Text())

	pairs := searchPairs(lineRunes)

	leader := countPairs(pairs)

	fmt.Println(leader)
}

func searchPairs(runes []rune) []string {
	pairs := []string{}
	for i := 0; i < len(runes)-1; i++ {
		if runes[i] == ' ' || runes[i+1] == ' ' {
			continue
		}
		result := string(runes[i : i+2])
		pairs = append(pairs, result)
	}
	return pairs
}

func countPairs(pairs []string) string {

	mapPairs := make(map[string]int)

	for _, pair := range pairs {
		mapPairs[pair]++
	}

	var maxKey string
	var maxValue int
	first := true

	for key, value := range mapPairs {
		if first || value > maxValue {
			maxValue = value
			maxKey = key
			first = false
		} else if value == maxValue {
			if key > maxKey {
				maxKey = key
			}
		}
	}
	return maxKey
}

