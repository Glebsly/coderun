package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	//TODO сделать циклом
	times := make([]string, 4)
	parsedTime := make([]int, 4)

	for i := 0; i < 4; i++ {
		scanner.Scan()
		times[i] = scanner.Text()
		parts := strings.SplitN(times[i], ":", 2)
		hours, _ := strconv.Atoi(parts[0])
		minutes, _ := strconv.Atoi(parts[1])
		parsedTime[i] = hours*60 + minutes
	}

	andrewStart := parsedTime[0]
	borisStart := parsedTime[1]
	andrewLap := parsedTime[2]
	borisLap := parsedTime[3]

	if (borisStart-andrewStart)%gcd(andrewLap, borisLap) != 0 {
		fmt.Println("Never")
		return
	}

	andrewNext := andrewStart + andrewLap
	borisNext := borisStart + borisLap

	for andrewNext != borisNext {
		if andrewNext < borisNext {
			andrewNext += andrewLap
		} else {
			borisNext += borisLap
		}
	}

	startTime, err := time.Parse("02.01.2006 15:04", "25.07.2026 00:00")
	if err != nil {
		fmt.Println(err)
		return
	}
	meeting := startTime.Add(time.Duration(andrewNext) * time.Minute)

	fmt.Println(meeting.Weekday())
	fmt.Println(meeting.Format("15:04"))

}

func gcd(lap1 int, lap2 int) int {
	for lap2 != 0 {
		lap1, lap2 = lap2, lap1%lap2
	}
	return lap1
}
