package main

import "fmt"

type RoomSetup struct {
	Room      string
	Projector bool
}

type WorkshopPlan struct {
	Seats int
	Setup RoomSetup
}

func prepareWorkshop(plan WorkshopPlan, extraSeats int) WorkshopPlan {
	plan.Seats += extraSeats
	plan.Setup.Projector = true
	return plan
}

func main() {
	original := WorkshopPlan{
		Seats: 12,
		Setup: RoomSetup{Room: "A-12"},
	}
	var draft WorkshopPlan = original
	draft.Setup.Room = "B-07"

	prepared := prepareWorkshop(draft, 4)
	fmt.Printf("Исходный план: %s, мест: %d, проектор: %t\n", original.Setup.Room, original.Seats, original.Setup.Projector)
	fmt.Printf("Черновик: %s, мест: %d, проектор: %t\n", draft.Setup.Room, draft.Seats, draft.Setup.Projector)
	fmt.Printf("Подготовленный план: %s, мест: %d, проектор: %t\n", prepared.Setup.Room, prepared.Seats, prepared.Setup.Projector)
}
