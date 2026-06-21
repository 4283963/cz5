package handlers

import (
	"database/sql"
	"math"
	"net/http"
	"strconv"

	"grain-dryer-backend/internal/database"
	"grain-dryer-backend/internal/models"
	"grain-dryer-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func GetStatistics(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	location := c.Query("location")

	query := `
		SELECT d.id, d.name, d.location,
		       COUNT(r.id),
		       COALESCE(SUM(r.input_weight), 0),
		       COALESCE(SUM(r.drying_hours), 0),
		       COALESCE(SUM(r.power_consumption), 0),
		       COALESCE(AVG(r.quality_factor), 0),
		       COALESCE(AVG(r.initial_moisture - r.final_moisture), 0)
		FROM dryers d
		LEFT JOIN operation_records r ON d.id = r.dryer_id
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if startDate != "" {
		query += ` AND (r.operation_date IS NULL OR r.operation_date >= $` + argIndexStr(argIndex) + `)`
		args = append(args, startDate)
		argIndex++
	}

	if endDate != "" {
		query += ` AND (r.operation_date IS NULL OR r.operation_date <= $` + argIndexStr(argIndex) + `)`
		args = append(args, endDate)
		argIndex++
	}

	if location != "" {
		query += ` AND d.location LIKE $` + argIndexStr(argIndex)
		args = append(args, "%"+location+"%")
		argIndex++
	}

	query += ` GROUP BY d.id, d.name, d.location ORDER BY d.id`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var stats []models.Statistics
	for rows.Next() {
		var s models.Statistics
		var totalRecords sql.NullInt64
		var totalWeight, totalHours, totalPower, avgQuality, moistureReduction sql.NullFloat64

		if err := rows.Scan(
			&s.DryerID, &s.DryerName, &s.DryerLocation,
			&totalRecords, &totalWeight, &totalHours, &totalPower,
			&avgQuality, &moistureReduction,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		s.TotalRecords = int(totalRecords.Int64)
		s.TotalWeight = totalWeight.Float64
		s.TotalHours = totalHours.Float64
		s.TotalPower = totalPower.Float64
		s.AvgQualityFactor = utils.RoundFloat(avgQuality.Float64, 2)
		s.MoistureReduction = utils.RoundFloat(moistureReduction.Float64, 2)

		if s.TotalWeight > 0 {
			s.EnergyPerTon = utils.RoundFloat(s.TotalPower/s.TotalWeight, 2)
		}

		s.AvgEnergyGrade = calculateOverallGrade(s.AvgQualityFactor, s.EnergyPerTon, s.DryerLocation)

		stats = append(stats, s)
	}

	c.JSON(http.StatusOK, stats)
}

func GetSummary(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	query := `
		SELECT COUNT(DISTINCT d.id),
		       COALESCE(SUM(r.input_weight), 0),
		       COALESCE(SUM(r.drying_hours), 0),
		       COALESCE(SUM(r.power_consumption), 0),
		       COALESCE(AVG(r.quality_factor), 0),
		       COUNT(r.id)
		FROM dryers d
		LEFT JOIN operation_records r ON d.id = r.dryer_id
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if startDate != "" {
		query += ` AND (r.operation_date IS NULL OR r.operation_date >= $` + argIndexStr(argIndex) + `)`
		args = append(args, startDate)
		argIndex++
	}

	if endDate != "" {
		query += ` AND (r.operation_date IS NULL OR r.operation_date <= $` + argIndexStr(argIndex) + `)`
		args = append(args, endDate)
		argIndex++
	}

	var totalDryers, totalRecords int
	var totalWeight, totalHours, totalPower, avgQuality float64

	err := database.DB.QueryRow(query, args...).Scan(
		&totalDryers, &totalWeight, &totalHours, &totalPower, &avgQuality, &totalRecords,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	summary := map[string]interface{}{
		"total_dryers":      totalDryers,
		"total_records":     totalRecords,
		"total_weight":      utils.RoundFloat(totalWeight, 2),
		"total_hours":       utils.RoundFloat(totalHours, 2),
		"total_power":       utils.RoundFloat(totalPower, 2),
		"avg_quality":       utils.RoundFloat(avgQuality, 2),
		"energy_per_ton":    0.0,
		"avg_energy_grade":  calculateOverallGrade(avgQuality, 0, ""),
	}

	if totalWeight > 0 {
		summary["energy_per_ton"] = utils.RoundFloat(totalPower/totalWeight, 2)
		summary["avg_energy_grade"] = calculateOverallGrade(avgQuality, totalPower/totalWeight, "")
	}

	c.JSON(http.StatusOK, summary)
}

func argIndexStr(i int) string {
	return strconv.Itoa(i)
}

func calculateOverallGrade(qualityFactor, energyPerTon float64, location string) string {
	if math.IsNaN(qualityFactor) || qualityFactor <= 0 {
		return "-"
	}
	params := utils.GetLocationParams(location)
	score := qualityFactor - energyPerTon*2

	switch {
	case score >= 85-params.GradeThresholdBoost:
		return "A+"
	case score >= 75-params.GradeThresholdBoost:
		return "A"
	case score >= 65-params.GradeThresholdBoost:
		return "B"
	case score >= 55-params.GradeThresholdBoost:
		return "C"
	case score >= 45-params.GradeThresholdBoost:
		return "D"
	default:
		return "E"
	}
}
