package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	tasks, _ := strconv.Atoi(scanner.Text())
	for i := 0; i < tasks; i++ {
		scanner.Scan()
		taskAtr[i] = scanner.Text()
		task := strings.SplitN(times[i], ":", 2)
		hours, _ := strconv.Atoi(parts[0])
		minutes, _ := strconv.Atoi(parts[1])
		parsedTime[i] = hours*60 + minutes
	}
}
