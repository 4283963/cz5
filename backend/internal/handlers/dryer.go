package handlers

import (
	"net/http"
	"strconv"

	"grain-dryer-backend/internal/database"
	"grain-dryer-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func GetDryers(c *gin.Context) {
	location := c.Query("location")

	query := `SELECT id, name, model, location, capacity, status, created_at, updated_at FROM dryers`
	args := []interface{}{}

	if location != "" {
		query += ` WHERE location LIKE $1`
		args = append(args, "%"+location+"%")
	}

	query += ` ORDER BY created_at DESC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var dryers []models.Dryer
	for rows.Next() {
		var d models.Dryer
		if err := rows.Scan(&d.ID, &d.Name, &d.Model, &d.Location, &d.Capacity, &d.Status, &d.CreatedAt, &d.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		dryers = append(dryers, d)
	}

	c.JSON(http.StatusOK, dryers)
}

func GetDryer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dryer ID"})
		return
	}

	var d models.Dryer
	err = database.DB.QueryRow(`SELECT id, name, model, location, capacity, status, created_at, updated_at FROM dryers WHERE id = $1`, id).
		Scan(&d.ID, &d.Name, &d.Model, &d.Location, &d.Capacity, &d.Status, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dryer not found"})
		return
	}

	c.JSON(http.StatusOK, d)
}

func CreateDryer(c *gin.Context) {
	var d models.Dryer
	if err := c.ShouldBindJSON(&d); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if d.Status == "" {
		d.Status = "active"
	}

	err := database.DB.QueryRow(
		`INSERT INTO dryers (name, model, location, capacity, status) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`,
		d.Name, d.Model, d.Location, d.Capacity, d.Status,
	).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, d)
}

func UpdateDryer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dryer ID"})
		return
	}

	var d models.Dryer
	if err := c.ShouldBindJSON(&d); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := database.DB.Exec(
		`UPDATE dryers SET name = $1, model = $2, location = $3, capacity = $4, status = $5, updated_at = CURRENT_TIMESTAMP WHERE id = $6`,
		d.Name, d.Model, d.Location, d.Capacity, d.Status, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dryer not found"})
		return
	}

	d.ID = id
	c.JSON(http.StatusOK, d)
}

func DeleteDryer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dryer ID"})
		return
	}

	result, err := database.DB.Exec(`DELETE FROM dryers WHERE id = $1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dryer not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dryer deleted successfully"})
}
