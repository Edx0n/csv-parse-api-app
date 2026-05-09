package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/csv-parse-api-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handlers.NewCSVHandler()

	e.GET("/csv", h.List)
	e.POST("/csv", h.Create)
	e.GET("/csv/:id", h.Get)
	e.PUT("/csv/:id", h.Update)
	e.DELETE("/csv/:id", h.Delete)
	e.GET("/csv/:id/summary", h.Summary)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}