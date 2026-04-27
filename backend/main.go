package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/link-board-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handlers.NewLinkHandler()

	e.GET("/links", h.List)
	e.POST("/links", h.Create)
	e.GET("/links/:id", h.Get)
	e.PUT("/links/:id", h.Update)
	e.DELETE("/links/:id", h.Delete)
	e.GET("/stats", h.Stats)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}