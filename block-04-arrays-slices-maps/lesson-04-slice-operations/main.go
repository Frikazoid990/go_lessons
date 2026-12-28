package main

import "fmt"

func main() {
	a := [...]int{101, 102, 0}
	viewA := a[:3:3]
	queueA := a[:2:3]
	b := [...]int{101, 102, 0}
	viewB := b[:3:3]
	queueB := b[:2:2]
	resA := enqueue(queueA, 103)
	fmt.Println("Опыт A", "| cap(queueA) =", (cap(queueA)), "| len(queueA) =", len(queueA), "| len(resA) =", len(resA), "| viewA =", viewA, "| array A =", a)
	resB := enqueue(queueB, 103)
	fmt.Println("Опыт B", "| cap(queueB) =", (cap(queueB)), "| len(queueB) =", len(queueB), "| len(resB) =", len(resB), "| viewB =", viewB, "| array B =", b)

	items := []int{101, 0, 102, 103, 0}
	var queue []int
	fmt.Println(items, " ", queue, len(queue), cap(queue))
	for i, obj := range items {
		if obj == 0 {
			continue
		}
		fmt.Printf("Исходный индекс и номер: %d %d\n", i, obj)
		queue = enqueue(queue, obj)
	}
	fmt.Printf("Очередь: %v\n", queue)
	snapshot := make([]int, len(queue))
	copyNumb := copy(snapshot, queue)
	fmt.Println("Скопировано:", copyNumb)
	queue[0] = 201
	fmt.Println("Очередь после изменения:", queue)
	fmt.Println("Снимок:", snapshot)
}

func enqueue(sl []int, numb int) []int {
	return append(sl, numb)
}
