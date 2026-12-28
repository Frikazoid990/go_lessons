package main

import "fmt"

func main() {
	batch := make([]int, 2, 5)
	fmt.Println(batch, len(batch), cap(batch))
	batch[0] = 14
	batch[1] = 18
	expanded := batch[:4]
	fmt.Println(expanded, len(expanded), cap(expanded))
	expanded[2] = 21
	expanded[3] = 25
	fmt.Println("После записи:", expanded, len(expanded), cap(expanded))
	fmt.Println(batch, len(batch), cap(batch))
	preview := expanded[0:2:3]
	fmt.Println(preview, len(preview), cap(preview))
	res, br := tryResizeSlice(preview, 0)
	res1, br1 := tryResizeSlice(preview, 3)
	res2, br2 := tryResizeSlice(preview, 4)
	res3, br3 := tryResizeSlice(preview, -1)
	fmt.Println(res, len(res), cap(res), br)
	fmt.Println(res1, len(res1), cap(res1), br1)
	fmt.Println(res2, len(res2), cap(res2), br2)
	fmt.Println(res3, len(res3), cap(res3), br3)
	fmt.Println(preview, len(preview), cap(preview))
}

func tryResizeSlice(slice []int, len int) ([]int, bool) {
	if len >= 0 && len <= cap(slice) {
		return slice[:len], true
	} else {
		return slice, false
	}
}
