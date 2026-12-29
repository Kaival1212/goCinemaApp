package show

import "time"

type Show struct {
	ID       int       `json:"id"`
	MovieID  int       `json:"movie_id"`
	ScreenID int       `json:"screen_id"`
	ShowTime time.Time `json:"show_time"`
}


