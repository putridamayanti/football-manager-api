package handlers

import (
	"fmt"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"football-team-manager/internal/services"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type TeamHandler struct {
	service       services.TeamService
	playerService services.TeamPlayerService
}

func NewTeamHandler(service services.TeamService, playerService services.TeamPlayerService) *TeamHandler {
	return &TeamHandler{service: service, playerService: playerService}
}

func (h *TeamHandler) FindAll(c *gin.Context) {
	result, err := h.service.FindAll(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results := make([]models.Team, 0)
	for _, team := range result {
		team.Logo = strings.ReplaceAll(team.Logo, "./", fmt.Sprintf("%s/", os.Getenv("APP_URL")))
		results = append(results, team)
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (h *TeamHandler) FindByID(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *TeamHandler) Create(c *gin.Context) {
	err := c.Request.ParseMultipartForm(2 << 20) // 32MB max
	if err != nil {
		log.Printf("ParseMultipartForm error: %s", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var request dtos.TeamRequest
	if err := c.ShouldBindWith(&request, binding.FormMultipart); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, err := c.FormFile("logo_file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprint(time.Now().Unix()) + ext
	path := "./uploads/" + filename

	uploadsDir := "./uploads"
	if _, err := os.Stat(uploadsDir); os.IsNotExist(err) {
		err := os.Mkdir(uploadsDir, os.ModePerm)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	err = c.SaveUploadedFile(file, path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	request.Logo = path

	res, err := h.service.Create(c, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *TeamHandler) FindPlayerByID(c *gin.Context) {
	id := c.Param("id")

	result, err := h.playerService.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *TeamHandler) Update(c *gin.Context) {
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

func (h *TeamHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	err := h.service.Delete(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": true})
}

func (h *TeamHandler) FindAllPlayer(c *gin.Context) {
	result, err := h.playerService.FindAll(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *TeamHandler) CreatePlayer(c *gin.Context) {
	var request dtos.TeamPlayerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.playerService.Create(c, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *TeamHandler) UpdatePlayer(c *gin.Context) {
	id := c.Param("id")

	item, err := h.playerService.FindByID(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.playerService.Update(c, *item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *TeamHandler) DeletePlayer(c *gin.Context) {
	id := c.Param("id")

	err := h.playerService.Delete(c, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": true})
}
