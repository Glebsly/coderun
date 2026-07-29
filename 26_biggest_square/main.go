package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

//https://coderun.yandex.ru/selections/2024-summer-backend/problems/biggest-square

func main() {

	var biggest int
	var coor []int

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	size := strings.Fields(scanner.Text())

	height, err := strconv.Atoi(size[0])
	if err != nil {
		fmt.Println("некорректный параметр")
		return
	}
	width, err := strconv.Atoi(size[1])
	if err != nil {
		fmt.Println("некорректный параметр")
		return
	}

	//собираем весь участок
	field := make([][]int, height)

	for i := 0; i < height; i++ {
		scanner.Scan()
		row := strings.Fields(scanner.Text())

		field[i] = make([]int, width)

		for j := 0; j < width; j++ {
			field[i][j], _ = strconv.Atoi(row[j])
		}
	}
	//проверям соседние клетки
	am := make([][]int, height)

	for i := 0; i < height; i++ {
		am[i] = make([]int, width)
	}

	biggest = 1
	coor = []int{1, 1}

	if height == 1 || width == 1 {
		fmt.Println(biggest)
		fmt.Println(coor[0], coor[1])
		return
	}

	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			if i == 0 || j == 0 {
				am[i][j] = field[i][j]
				continue
			}
			if field[i][j] == 1 {
				am[i][j] = 1 + min(am[i][j-1], am[i-1][j], am[i-1][j-1])
			}
		}
	}

	for i := 1; i < height; i++ {
		for j := 1; j < width; j++ {
			if am[i][j] >= biggest {
				biggest = am[i][j]
				coor = []int{i - am[i][j] + 2, j - am[i][j] + 2}
			}
		}
	}

	fmt.Println(biggest)
	fmt.Println(coor[0], coor[1])

}
