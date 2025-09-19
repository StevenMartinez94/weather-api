package weather

// Response is what our API returns to clients.
type Response struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Units     string  `json:"units"`
	Current   Current `json:"current"`
	Source    string  `json:"source"`
	Cached    bool    `json:"cached"`
}

type Current struct {
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"wind_speed"`
	WindDir     float64 `json:"wind_direction"`
	TimeISO     string  `json:"time_iso"`
}
