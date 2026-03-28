package handlers

import (
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	service      services.MatchService
	eventService services.MatchEventService
}

func NewMatchHandler(service services.MatchService, eventService services.MatchEventService) *MatchHandler {
	return &MatchHandler{service: service, eventService: eventService}
}

func (h *MatchHandler) FindAll(c *gin.Context) {
	var filter *dtos.MatchQuery
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.FindAll(c, filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *MatchHandler) FindByID(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *MatchHandler) FindReport(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.FindWithReport(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *MatchHandler) Create(c *gin.Context) {
	var request dtos.MatchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.service.Create(c, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *MatchHandler) Update(c *gin.Context) {
	id := c.Param("id")

	item, err := h.service.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.service.Update(c, *item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *MatchHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	err := h.service.Delete(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": true})
}

func (h *MatchHandler) FindEvents(c *gin.Context) {
	var filter dtos.MatchEventQuery
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.eventService.FindAll(c, filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *MatchHandler) CreateEvent(c *gin.Context) {
	var request dtos.MatchEventRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.eventService.Create(c, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *MatchHandler) FindEventById(c *gin.Context) {
	id := c.Param("id")

	result, err := h.eventService.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *MatchHandler) UpdateEvent(c *gin.Context) {
	id := c.Param("id")

	item, err := h.eventService.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.eventService.Update(c, *item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *MatchHandler) DeleteEvent(c *gin.Context) {
	id := c.Param("id")

	err := h.eventService.Delete(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": true})
}
