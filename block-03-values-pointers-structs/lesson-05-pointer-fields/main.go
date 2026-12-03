package main

import (
	"fmt"
	entity "lesson-05-pointer-fields/Entity"
	services "lesson-05-pointer-fields/Services"
)

func main() {
	main := 12
	reserve := 8

	original := entity.IrrigationPlan{
		Zone:    "Север",
		Reserve: &main,
	}
	trial := original
	trial.Zone = "Юг"

	fmt.Printf("Зоны: %s %s\n", original.Zone, trial.Zone)

	res1 := services.Water(trial, 3)

	fmt.Printf("Общий бак: %t %d %d\n", res1, *original.Reserve, *trial.Reserve)

	res2 := services.ConnectReserve(&trial, &reserve)
	res3 := services.Water(trial, 8)

	fmt.Printf("Другой бак: %v %v %v %v\n", res2, res3, *original.Reserve, *trial.Reserve)

	res4 := services.Water(trial, 1)
	fmt.Printf("Пустой бак: %v %v\n", res4, *trial.Reserve)

	res5 := services.ConnectReserve(&trial, nil)
	res6 := services.Water(trial, 1)
	res7 := services.ConnectReserve(nil, &main)

	fmt.Printf("Отключение: %v %v %v %v\n", res5, res6, res7, *original.Reserve)

}
