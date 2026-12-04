package main

type TicketPrice int
type SeatCount int
type LegacyPrice = TicketPrice

func main() {
	rawPrice := 1200
	price := LegacyPrice(rawPrice)

	var seats SeatCount = 3

	res1 := totalCost(price, seats)

	println("Итого, коп.", res1)

}

func totalCost(tp TicketPrice, sc SeatCount) int {
	return int(tp) * int(sc)
}
