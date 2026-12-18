package main

import "fmt"

func main() {
	baseline := [3]int{100, 200, 300}
	draft := baseline
	draft[0] = 150

	s, r := previewTotal(draft, 2, 400)
	fmt.Printf("Допустимый индекс: %d %t\n", s, r)
	s1, r1 := previewTotal(draft, 3, 400)
	fmt.Printf("Индекс вне массива: %d %t\n", s1, r1)
	fmt.Println("Исходный план:", baseline)
	fmt.Println("Черновик:", draft)
}

func previewTotal(array [3]int, index int, newLimit int) (int, bool) {
	if (index < 0 || index == len(array) || index >= len(array)) || newLimit < 0 {
		return 0, false
	}
	array[index] = newLimit
	var sum int
	for i := 0; i < len(array); i++ {
		sum += array[i]
	}
	return sum, true
}
