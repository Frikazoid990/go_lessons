package services

import (
	entity "lesson-05-pointer-fields/Entity"
)

func Water(plan entity.IrrigationPlan, liters int) bool {

	if liters < 0 {
		return false
	}
	if plan.Reserve == nil {
		return false
	}
	if *plan.Reserve < liters {
		return false
	} else {
		*plan.Reserve -= liters
		return true
	}
}

func ConnectReserve(plan *entity.IrrigationPlan, reserve *int) bool {
	if plan == nil {
		return false
	} else {
		plan.Reserve = reserve
		return true
	}
}
