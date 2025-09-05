package vehicles

import (
	"net/http"
	"strconv"

	"github.com/Jonas-Hcr/crud-golang.git/pkg/models"
	"github.com/gin-gonic/gin"
)

func SetRoutes(r *gin.Engine, repo *Repository) {
	r.GET("/vehicles", func(c *gin.Context) { getAllVehicles(c, repo) })
	r.GET("/vehicles/:id", func(c *gin.Context) { getVehicleByID(c, repo) })
	r.POST("/vehicles", func(c *gin.Context) { createVehicle(c, repo) })
	r.PUT("/vehicles/:id", func(c *gin.Context) { updateVehicle(c, repo) })
	r.DELETE("/vehicles/:id", func(c *gin.Context) { deleteVehicle(c, repo) })
}

func getAllVehicles(c *gin.Context, repo *Repository) {
	vehicles, err := repo.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vehicles})
}

func getVehicleByID(c *gin.Context, repo *Repository) {
	id := c.Param("id")
	vehicleID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	vehicle, err := repo.GetByID(c.Request.Context(), vehicleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vehicle})
}

func createVehicle(c *gin.Context, repo *Repository) {
	var vehicle models.Vehicles
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := repo.Create(c.Request.Context(), &vehicle); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": vehicle})
}

func updateVehicle(c *gin.Context, repo *Repository) {
	var vehicle models.Vehicles
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := repo.Update(c.Request.Context(), &vehicle); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vehicle})
}

func deleteVehicle(c *gin.Context, repo *Repository) {
	id := c.Param("id")
	vehicleID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := repo.Delete(c.Request.Context(), vehicleID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "Vehicle deleted"})
}