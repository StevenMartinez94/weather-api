package openmeteo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Client struct{ http *http.Client }

func NewClient(h *http.Client) *Client { return &Client{http: h} }

// CurrentWeather is the subset we care about from Open-Meteo.
type CurrentWeather struct {
	Temperature   float64
	WindSpeed     float64
	WindDirection float64
	TimeISO       string
}

// raw shapes from Open-Meteo
// https://open-meteo.com/en/docs#latitude=...&current_weather=true

type omResponse struct {
	Latitude       float64    `json:"latitude"`
	Longitude      float64    `json:"longitude"`
	GenerationTime float64    `json:"generationtime_ms"`
	UTCOffsetSec   int        `json:"utc_offset_seconds"`
	Timezone       string     `json:"timezone"`
	Elevation      float64    `json:"elevation"`
	CurrentWeather *omCurrent `json:"current_weather"`
}

type omCurrent struct {
	Temperature   float64 `json:"temperature"`
	Windspeed     float64 `json:"windspeed"`
	Winddirection float64 `json:"winddirection"`
	Time          string  `json:"time"`
}

func (c *Client) Current(lat, lon float64, units string) (CurrentWeather, error) {
	// map units to Open-Meteo params
	var tempUnit, windUnit string
	switch units {
	case "metric":
		tempUnit = "celsius"
		windUnit = "kmh" // km/h
	case "imperial":
		tempUnit = "fahrenheit"
		windUnit = "mph"
	default:
		return CurrentWeather{}, errors.New("unsupported units")
	}

	endpoint := "https://api.open-meteo.com/v1/forecast"
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("current_weather", "true")
	q.Set("temperature_unit", tempUnit)
	q.Set("windspeed_unit", windUnit)
	q.Set("timezone", "auto")

	req, err := http.NewRequest(http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return CurrentWeather{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return CurrentWeather{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, _ := io.ReadAll(resp.Body)
		return CurrentWeather{}, fmt.Errorf("open-meteo status %d: %s", resp.StatusCode, string(b))
	}
	var om omResponse
	if err := json.NewDecoder(resp.Body).Decode(&om); err != nil {
		return CurrentWeather{}, err
	}
	if om.CurrentWeather == nil {
		return CurrentWeather{}, errors.New("missing current_weather")
	}

	return CurrentWeather{
		Temperature:   om.CurrentWeather.Temperature,
		WindSpeed:     om.CurrentWeather.Windspeed,
		WindDirection: om.CurrentWeather.Winddirection,
		TimeISO:       om.CurrentWeather.Time,
	}, nil
}
