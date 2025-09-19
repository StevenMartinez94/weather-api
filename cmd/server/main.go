package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/stevenmartinez94/weather-api/internal/openmeteo"
	"github.com/stevenmartinez94/weather-api/internal/weather"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	e := echo.New()
	e.HideBanner = true
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{Format: `${time_rfc3339} ${remote_ip} ${method} ${uri} ${status} ${latency_human}\n`}))

	client := openmeteo.NewClient(&http.Client{Timeout: 10 * time.Second})
	cacheTTL := 60 * time.Second
	h := weather.NewHandler(client, cacheTTL)

	e.GET("/healthz", func(c echo.Context) error { return c.NoContent(http.StatusOK) })
	e.GET("/weather", h.GetWeather)

	log.Printf("listening on :%s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
