package handlers

import (
	"net/http"
	"strconv"

	"grain-dryer-backend/internal/database"
	"grain-dryer-backend/internal/models"
	"grain-dryer-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func GetRecords(c *gin.Context) {
	dryerID := c.Query("dryer_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	query := `
		SELECT r.id, r.dryer_id, r.operation_date, r.grain_type, r.input_weight,
		       r.drying_hours, r.initial_moisture, r.final_moisture, r.power_consumption,
		       r.quality_factor, r.energy_grade, r.notes, r.created_at, r.updated_at,
		       d.name, d.location
		FROM operation_records r
		LEFT JOIN dryers d ON r.dryer_id = d.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if dryerID != "" {
		query += ` AND r.dryer_id = $` + strconv.Itoa(argIndex)
		args = append(args, dryerID)
		argIndex++
	}

	if startDate != "" {
		query += ` AND r.operation_date >= $` + strconv.Itoa(argIndex)
		args = append(args, startDate)
		argIndex++
	}

	if endDate != "" {
		query += ` AND r.operation_date <= $` + strconv.Itoa(argIndex)
		args = append(args, endDate)
		argIndex++
	}

	query += ` ORDER BY r.operation_date DESC, r.created_at DESC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var records []models.OperationRecord
	for rows.Next() {
		var r models.OperationRecord
		if err := rows.Scan(
			&r.ID, &r.DryerID, &r.OperationDate, &r.GrainType, &r.InputWeight,
			&r.DryingHours, &r.InitialMoisture, &r.FinalMoisture, &r.PowerConsumption,
			&r.QualityFactor, &r.EnergyGrade, &r.Notes, &r.CreatedAt, &r.UpdatedAt,
			&r.DryerName, &r.DryerLocation,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		records = append(records, r)
	}

	c.JSON(http.StatusOK, records)
}

func GetRecord(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid record ID"})
		return
	}

	var r models.OperationRecord
	err = database.DB.QueryRow(`
		SELECT r.id, r.dryer_id, r.operation_date, r.grain_type, r.input_weight,
		       r.drying_hours, r.initial_moisture, r.final_moisture, r.power_consumption,
		       r.quality_factor, r.energy_grade, r.notes, r.created_at, r.updated_at,
		       d.name, d.location
		FROM operation_records r
		LEFT JOIN dryers d ON r.dryer_id = d.id
		WHERE r.id = $1
	`, id).Scan(
		&r.ID, &r.DryerID, &r.OperationDate, &r.GrainType, &r.InputWeight,
		&r.DryingHours, &r.InitialMoisture, &r.FinalMoisture, &r.PowerConsumption,
		&r.QualityFactor, &r.EnergyGrade, &r.Notes, &r.CreatedAt, &r.UpdatedAt,
		&r.DryerName, &r.DryerLocation,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	c.JSON(http.StatusOK, r)
}

func CreateRecord(c *gin.Context) {
	var r models.OperationRecord
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	location := ""
	err := database.DB.QueryRow(`SELECT location FROM dryers WHERE id = $1`, r.DryerID).Scan(&location)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "烘干机不存在"})
		return
	}

	result := utils.CalculateQualityAndEnergy(
		r.InitialMoisture,
		r.FinalMoisture,
		r.PowerConsumption,
		r.InputWeight,
		r.DryingHours,
		location,
	)
	r.QualityFactor = result.QualityFactor
	r.EnergyGrade = result.EnergyGrade
	r.DryerLocation = location

	err = database.DB.QueryRow(`
		INSERT INTO operation_records (
			dryer_id, operation_date, grain_type, input_weight, drying_hours,
			initial_moisture, final_moisture, power_consumption, quality_factor,
			energy_grade, notes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`,
		r.DryerID, r.OperationDate, r.GrainType, r.InputWeight, r.DryingHours,
		r.InitialMoisture, r.FinalMoisture, r.PowerConsumption, r.QualityFactor,
		r.EnergyGrade, r.Notes,
	).Scan(&r.ID, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, r)
}

func UpdateRecord(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid record ID"})
		return
	}

	var r models.OperationRecord
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	location := ""
	err = database.DB.QueryRow(`SELECT location FROM dryers WHERE id = $1`, r.DryerID).Scan(&location)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "烘干机不存在"})
		return
	}

	result := utils.CalculateQualityAndEnergy(
		r.InitialMoisture,
		r.FinalMoisture,
		r.PowerConsumption,
		r.InputWeight,
		r.DryingHours,
		location,
	)
	r.QualityFactor = result.QualityFactor
	r.EnergyGrade = result.EnergyGrade
	r.DryerLocation = location

	res, err := database.DB.Exec(`
		UPDATE operation_records SET
			dryer_id = $1, operation_date = $2, grain_type = $3, input_weight = $4,
			drying_hours = $5, initial_moisture = $6, final_moisture = $7,
			power_consumption = $8, quality_factor = $9, energy_grade = $10,
			notes = $11, updated_at = CURRENT_TIMESTAMP
		WHERE id = $12
	`,
		r.DryerID, r.OperationDate, r.GrainType, r.InputWeight, r.DryingHours,
		r.InitialMoisture, r.FinalMoisture, r.PowerConsumption, r.QualityFactor,
		r.EnergyGrade, r.Notes, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	r.ID = id
	c.JSON(http.StatusOK, r)
}

func DeleteRecord(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid record ID"})
		return
	}

	result, err := database.DB.Exec(`DELETE FROM operation_records WHERE id = $1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Record deleted successfully"})
}
