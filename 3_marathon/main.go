package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	//TODO сделать циклом
	times := make([]string, 4)
	//parsedTime := make([]time.Time, 4)

	for i := 0; i < 4; i++ {
		scanner.Scan()
		times[i] = scanner.Text()

	}

	andrewStart, _ := time.Parse("15:04", times[0])
	borisStart, _ := time.Parse("15:04", times[1])

	var hours, minutes int
	fmt.Sscanf(times[2], "%d:%d", &hours, &minutes)
	andrewLap := time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute
	fmt.Sscanf(times[3], "%d:%d", &hours, &minutes)
	borisLap := time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute

	andrewStart = time.Date(
		2025, time.July, 25,
		andrewStart.Hour(),
		andrewStart.Minute(),
		0,
		0,
		time.Local,
	)
	borisStart = time.Date(
		2025, time.July, 25,
		borisStart.Hour(),
		borisStart.Minute(),
		0,
		0,
		time.Local,
	)

	for i := 0; i < 20; i++ {
		if andrewStart.Equal(borisStart) {
			fmt.Println(andrewStart.Weekday())
		}

		andrewStart = andrewStart.Add(andrewLap)
		borisStart = borisStart.Add(borisLap)
		fmt.Println(andrewStart)
		fmt.Println(borisStart)

	}
}
