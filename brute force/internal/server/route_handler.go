package server

import (
	"fmt"
	"net/http"
	"strings"

	"route-bot/internal/api/mapbox"
	"route-bot/internal/geo"
	"route-bot/pkg/logger"

	"github.com/gin-gonic/gin"
)

type RouteHandler struct {
	mapboxClient *mapbox.Client
	logger       *logger.Logger
}

type routeRequest struct {
	From      string `json:"from" binding:"required"`
	To        string `json:"to" binding:"required"`
	FromIndex *int   `json:"from_index,omitempty"`
	ToIndex   *int   `json:"to_index,omitempty"`
}

type locationResponse struct {
	PlaceName string  `json:"place_name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type locationOption struct {
	Index     int     `json:"index"`
	PlaceName string  `json:"place_name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type routeResponse struct {
	From struct {
		Input        string           `json:"input"`
		Resolved     locationResponse `json:"resolved"`
		Alternatives []locationOption `json:"alternatives,omitempty"`
	} `json:"from"`
	To struct {
		Input        string           `json:"input"`
		Resolved     locationResponse `json:"resolved"`
		Alternatives []locationOption `json:"alternatives,omitempty"`
	} `json:"to"`
	DistanceKm   float64 `json:"distance_km"`
	DurationMin  float64 `json:"duration_min"`
	DurationHour float64 `json:"duration_hours"`
	MapURL       string  `json:"map_url"`
}

func NewRouteHandler(mapboxToken string, logger *logger.Logger) *RouteHandler {
	return &RouteHandler{
		mapboxClient: mapbox.NewClient(mapboxToken),
		logger:       logger,
	}
}

func (h *RouteHandler) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", h.health)
	router.POST("/route", h.route)
	h.registerWebRoutes(router)
}

func (h *RouteHandler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *RouteHandler) route(c *gin.Context) {
	var req routeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	req.From = strings.TrimSpace(req.From)
	req.To = strings.TrimSpace(req.To)

	if req.From == "" || req.To == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "fields 'from' and 'to' must be non-empty strings",
		})
		return
	}

	fromLocation, fromAlternatives, err := h.resolveLocation(req.From, req.FromIndex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "unable to resolve 'from' location",
			"detail": err.Error(),
		})
		return
	}

	toLocation, toAlternatives, err := h.resolveLocation(req.To, req.ToIndex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "unable to resolve 'to' location",
			"detail": err.Error(),
		})
		return
	}

	directions, err := h.mapboxClient.GetDirections(
		fromLocation.Longitude,
		fromLocation.Latitude,
		toLocation.Longitude,
		toLocation.Latitude,
	)
	if err != nil {
		h.logger.Error("failed to build route: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error":  "failed to build route",
			"detail": err.Error(),
		})
		return
	}

	route := directions.Routes[0]
	resp := routeResponse{
		DistanceKm:   route.Distance / 1000.0,
		DurationMin:  route.Duration / 60.0,
		DurationHour: route.Duration / 3600.0,
		MapURL: h.mapboxClient.GetStaticMapURL(
			fromLocation.Longitude,
			fromLocation.Latitude,
			toLocation.Longitude,
			toLocation.Latitude,
		),
	}

	resp.From.Input = req.From
	resp.From.Resolved = locationResponse{
		PlaceName: fromLocation.PlaceName,
		Latitude:  fromLocation.Latitude,
		Longitude: fromLocation.Longitude,
	}
	resp.From.Alternatives = fromAlternatives

	resp.To.Input = req.To
	resp.To.Resolved = locationResponse{
		PlaceName: toLocation.PlaceName,
		Latitude:  toLocation.Latitude,
		Longitude: toLocation.Longitude,
	}
	resp.To.Alternatives = toAlternatives

	c.JSON(http.StatusOK, resp)
}

func (h *RouteHandler) resolveLocation(input string, preferredIndex *int) (*geo.Location, []locationOption, error) {
	if geo.IsCoordinates(input) {
		location, err := geo.ParseCoordinates(input)
		if err != nil {
			return nil, nil, err
		}
		return location, nil, nil
	}

	geocodeResp, err := h.mapboxClient.Geocode(input)
	if err != nil {
		return nil, nil, err
	}

	selectedIndex := 0
	if preferredIndex != nil {
		selectedIndex = *preferredIndex
	}
	if selectedIndex < 0 || selectedIndex >= len(geocodeResp.Features) {
		return nil, nil, fmt.Errorf("index %d is out of range [0..%d]", selectedIndex, len(geocodeResp.Features)-1)
	}

	feature := geocodeResp.Features[selectedIndex]
	location := &geo.Location{
		Longitude: feature.Center[0],
		Latitude:  feature.Center[1],
		PlaceName: feature.PlaceName,
	}

	alternatives := make([]locationOption, 0, len(geocodeResp.Features))
	for i, candidate := range geocodeResp.Features {
		alternatives = append(alternatives, locationOption{
			Index:     i,
			PlaceName: candidate.PlaceName,
			Latitude:  candidate.Center[1],
			Longitude: candidate.Center[0],
		})
	}

	return location, alternatives, nil
}
