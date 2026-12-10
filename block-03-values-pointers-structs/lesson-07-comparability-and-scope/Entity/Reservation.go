package entity

type Reservation struct {
	Code  string
	Seats *int
}

func NewReservation(code string, count int) Reservation {
	available := count
	return Reservation{Code: code, Seats: &available}
}

func SameSeats(left, right Reservation) bool {
	if left.Seats == nil && right.Seats == nil {
		return true
	} else if left.Seats == nil || right.Seats == nil {
		return false
	} else {
		return *left.Seats == *right.Seats
	}
}
