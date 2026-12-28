package main

import "fmt"

func main() {
	batch := []int{2, 0, 1}
	res1 := retry(batch[0], batch[1], batch[2])
	fmt.Println(res1, batch)
	res2 := retry(batch...)
	fmt.Println(res2, batch)
	res3 := retry()
	fmt.Println(res3)
	res4 := retry(batch...)
	fmt.Println(res4, batch)
}

func retry(budget ...int) int {
	try := 0
	for i, v := range budget {
		if v > 0 {
			budget[i]--
			try++
		} else {
			continue
		}
	}
	return try
}
