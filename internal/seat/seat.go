package seat

type Seat struct {
	ID       int    `json:"id"`
	ScreenID int    `json:"screen_id"`
	RowLabel string `json:"row_label"`
	SeatNumber int    `json:"seat_number"`
}