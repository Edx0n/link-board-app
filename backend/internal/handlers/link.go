package handlers

import (
	"net/http"

	"github.com/Edx0n/link-board-app/internal/models"
	"github.com/Edx0n/link-board-app/internal/store"
	"github.com/labstack/echo/v4"
)

type LinkHandler struct {
	store *store.Store
}

func NewLinkHandler() *LinkHandler {
	return &LinkHandler{store: store.New()}
}

func (h *LinkHandler) List(c echo.Context) error {
	return c.JSON(http.StatusOK, h.store.List())
}

func (h *LinkHandler) Create(c echo.Context) error {
	req := new(models.CreateLinkRequest)
	if err := c.Bind(req); err != nil || req.URL == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}
	link := &models.Link{URL: req.URL, Title: "Fetched Title", Status: models.ToRead, Tags: req.Tags}
	h.store.Save(link)
	return c.JSON(http.StatusCreated, link)
}

func (h *LinkHandler) Get(c echo.Context) error {
	id := c.Param("id")
	link, ok := h.store.Get(id)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "Link not found")
	}
	return c.JSON(http.StatusOK, link)
}

func (h *LinkHandler) Update(c echo.Context) error {
	id := c.Param("id")
	link, ok := h.store.Get(id)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "Link not found")
	}
	var body models.Link
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid body")
	}
	link.Status = body.Status
	h.store.Save(link)
	return c.JSON(http.StatusOK, link)
}

func (h *LinkHandler) Delete(c echo.Context) error {
	h.store.Delete(c.Param("id"))
	return c.NoContent(http.StatusNoContent)
}

func (h *LinkHandler) Stats(c echo.Context) error {
	links := h.store.List()
	stats := models.StatsResponse{TotalCount: len(links), ByStatus: make(map[string]int)}
	for _, l := range links {
		stats.ByStatus[string(l.Status)]++
	}
	return c.JSON(http.StatusOK, stats)
}