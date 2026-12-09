package entity

type Reservation struct {
	Code  string
	Seats *int
}

func newReservation(code string, count int) Reservation {
	available := count
	return Reservation{Code: code, Seats: &available}
}

func sameSeats(left, right Reservation) {
	
}
