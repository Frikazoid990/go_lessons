package main

import "fmt"

func main() {
	stock := [...]int{12, 18, 24, 30}
	current := stock[:]
	dashboard := current
	res1 := receive(current, 1, 5)
	println("Приемка:", res1)
	dashboard[2] = 20
	fmt.Printf("Массив: %v\nРабочий срез: %v\nПанель: %v\n", stock, current, dashboard)
	res2 := receive(current, 4, 7)
	fmt.Printf("Неверный индекс: %t\n", res2)
	showTemporary(current)
	fmt.Printf("После временного каталога: %v\n", current)
}

func showTemporary(items []int) {
	items = []int{7, 9}
	items[0] = 8
	fmt.Printf("Временный каталог: %v\n", items)
}

func receive(items []int, index int, quantity int) bool {
	if index < 0 || !(index < len(items)) {
		println("Errors! Ivalid index")
		return false
	} else {
		items[index] += quantity
		return true
	}
}
