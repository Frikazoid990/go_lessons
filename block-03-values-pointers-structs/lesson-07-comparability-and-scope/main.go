package main

import (
	"fmt"
	"lesson-07-comparability-and-scope/Entity"
)

func main() {
	first := entity.NewReservation("A", 6)
	copied := first
	separate := entity.NewReservation("A", 6)
	fmt.Println("Сравнения до изменения:", first == copied, first == separate, entity.SameSeats(first, separate))
	*copied.Seats = 4
	fmt.Println("Места после изменения:", *first.Seats, *copied.Seats, *separate.Seats)
	fmt.Println("Сравнения после изменения:", first == copied, first == separate, entity.SameSeats(first, separate))
	copied.Code = "B"
	fmt.Println("После смены кода:", first == copied, entity.SameSeats(first, copied))
	var empty entity.Reservation
	fmt.Println("Без количества:", entity.SameSeats(first, empty), entity.SameSeats(empty, empty))
}
