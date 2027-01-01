package booking

type Booking struct{

	ID int `json:"id"`
	ShowID int `json:"show_id"`
	SeatID int `json:"seat_id"`
	CustomerEmail string `json:"customer_email"`
	PricePence int `json:"price_pence"`
	Status string `json:"status"`

}