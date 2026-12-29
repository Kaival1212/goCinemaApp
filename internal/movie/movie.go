package movie

type Movie struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	PricePence int64  `json:"price_pence"`
}
