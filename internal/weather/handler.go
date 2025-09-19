package weather

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/stevenmartinez94/weather-api/internal/openmeteo"
	"github.com/stevenmartinez94/weather-api/pkg/cache"
)

type Handler struct {
	client   *openmeteo.Client
	cache    *cache.TTLCache
	cacheTTL time.Duration
}

func NewHandler(client *openmeteo.Client, ttl time.Duration) *Handler {
	return &Handler{
		client:   client,
		cache:    cache.NewTTLCache(),
		cacheTTL: ttl,
	}
}

func (h *Handler) GetWeather(c echo.Context) error {
	latStr := c.QueryParam("lat")
	lonStr := c.QueryParam("lon")
	units := c.QueryParam("units")
	if units == "" {
		units = "metric"
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid lat")
	}
	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid lon")
	}

	units = strings.ToLower(units)
	if units != "metric" && units != "imperial" {
		return echo.NewHTTPError(http.StatusBadRequest, "units must be 'metric' or 'imperial'")
	}

	key := cacheKey(lat, lon, units)
	if v, ok := h.cache.Get(key); ok {
		resp := v.(Response)
		resp.Cached = true
		return c.JSON(http.StatusOK, resp)
	}

	cw, err := h.client.Current(lat, lon, units)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, fmt.Sprintf("upstream error: %v", err))
	}

	resp := Response{
		Latitude:  lat,
		Longitude: lon,
		Units:     units,
		Current: Current{
			Temperature: cw.Temperature,
			WindSpeed:   cw.WindSpeed,
			WindDir:     cw.WindDirection,
			TimeISO:     cw.TimeISO,
		},
		Source: "open-meteo",
		Cached: false,
	}

	h.cache.Set(key, resp, h.cacheTTL)
	return c.JSON(http.StatusOK, resp)
}

func cacheKey(lat, lon float64, units string) string {
	b := []byte(fmt.Sprintf("%.4f,%.4f,%s", lat, lon, units))
	sum := sha1.Sum(b)
	return hex.EncodeToString(sum[:])
}
