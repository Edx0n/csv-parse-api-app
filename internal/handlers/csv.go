package handlers

import (
	"net/http"

	"github.com/Edx0n/csv-parse-api-app/internal/models"
	"github.com/Edx0n/csv-parse-api-app/internal/store"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type CSVHandler struct {
	store *store.MemoryStore
}

func NewCSVHandler() *CSVHandler { return &CSVHandler{store: store.NewMemoryStore()} }

func (h *CSVHandler) List(c echo.Context) error { return c.JSON(http.StatusOK, h.store.GetAll()) }

func (h *CSVHandler) Create(c echo.Context) error {
	req := new(models.CreateRequest)
	if err := c.Bind(req); err != nil || req.Name == "" { return echo.NewHTTPError(http.StatusBadRequest) }
	id := uuid.New().String()
	h.store.Set(id, models.CSVData{ID: id, Name: req.Name, Content: req.Content})
	return c.JSON(http.StatusCreated, id)
}

func (h *CSVHandler) Get(c echo.Context) error {
	id := c.Param("id")
	val, ok := h.store.Get(id)
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	return c.JSON(http.StatusOK, val)
}

func (h *CSVHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if _, ok := h.store.Get(id); !ok { return echo.NewHTTPError(http.StatusNotFound) }
	req := new(models.CreateRequest)
	if err := c.Bind(req); err != nil { return echo.NewHTTPError(http.StatusBadRequest) }
	h.store.Set(id, models.CSVData{ID: id, Name: req.Name, Content: req.Content})
	return c.NoContent(http.StatusNoContent)
}

func (h *CSVHandler) Delete(c echo.Context) error {
	h.store.Delete(c.Param("id"))
	return c.NoContent(http.StatusNoContent)
}

func (h *CSVHandler) Summary(c echo.Context) error {
	id := c.Param("id")
	val, ok := h.store.Get(id)
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	return c.JSON(http.StatusOK, map[string]int{"row_count": len(val.Content)})
}