package openmeteo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testResp struct {
	CurrentWeather struct {
		Temperature   float64 `json:"temperature"`
		Windspeed     float64 `json:"windspeed"`
		Winddirection float64 `json:"winddirection"`
		Time          string  `json:"time"`
	} `json:"current_weather"`
}

func TestCurrent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(testResp{CurrentWeather: struct {
			Temperature   float64 `json:"temperature"`
			Windspeed     float64 `json:"windspeed"`
			Winddirection float64 `json:"winddirection"`
			Time          string  `json:"time"`
		}{Temperature: 20.5, Windspeed: 15, Winddirection: 123, Time: "2024-01-01T00:00"}})
	}))
	defer ts.Close()

	c := &Client{http: ts.Client()}
	// Monkey-patch endpoint by pointing resolver at our test server using http.DefaultTransport? Simpler: override URL via a tiny trick:
	oldDo := c.http.Do
	c.http = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		req.URL.Scheme = "http"
		req.URL.Host = ts.Listener.Addr().String()
		return oldDo(req)
	})}

	cw, err := c.Current(1, 2, "metric")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cw.Temperature != 20.5 || cw.WindSpeed != 15 || cw.WindDirection != 123 || cw.TimeISO == "" {
		t.Fatalf("bad mapping: %#v", cw)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
