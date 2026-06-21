package utils

import (
	"math"
)

type CalculationResult struct {
	QualityFactor float64
	EnergyGrade   string
}

func CalculateQualityAndEnergy(initialMoisture, finalMoisture, powerConsumption, inputWeight, dryingHours float64) CalculationResult {
	if inputWeight <= 0 || dryingHours <= 0 || initialMoisture <= 0 || finalMoisture <= 0 {
		return CalculationResult{
			QualityFactor: 0,
			EnergyGrade:   "-",
		}
	}

	moistureDiff := initialMoisture - finalMoisture
	if moistureDiff <= 0 {
		return CalculationResult{
			QualityFactor: 0,
			EnergyGrade:   "-",
		}
	}

	moistureRemoval := inputWeight * moistureDiff / 100

	var energyEfficiency float64
	if powerConsumption > 0 {
		energyEfficiency = moistureRemoval / powerConsumption
	} else {
		energyEfficiency = moistureRemoval / 0.01
	}

	safeInputWeight := inputWeight
	if safeInputWeight < 0.0001 {
		safeInputWeight = 0.0001
	}
	weightedHours := dryingHours / safeInputWeight

	qualityFactor := (moistureDiff * energyEfficiency * 10) / (weightedHours + 0.1)

	if math.IsNaN(qualityFactor) || math.IsInf(qualityFactor, 0) {
		qualityFactor = 0
	}

	qualityFactor = math.Round(qualityFactor*10000) / 10000

	if qualityFactor > 100 {
		qualityFactor = 100
	} else if qualityFactor < 0 {
		qualityFactor = 0
	}

	energyPerTon := powerConsumption / safeInputWeight
	if math.IsNaN(energyPerTon) || math.IsInf(energyPerTon, 0) {
		energyPerTon = 0
	}
	energyGrade := calculateEnergyGrade(energyPerTon, qualityFactor)

	return CalculationResult{
		QualityFactor: qualityFactor,
		EnergyGrade:   energyGrade,
	}
}

func calculateEnergyGrade(energyPerTon, qualityFactor float64) string {
	score := qualityFactor - energyPerTon*2

	switch {
	case score >= 85:
		return "A+"
	case score >= 75:
		return "A"
	case score >= 65:
		return "B"
	case score >= 55:
		return "C"
	case score >= 45:
		return "D"
	default:
		return "E"
	}
}

func RoundFloat(val float64, places int) float64 {
	shift := math.Pow(10, float64(places))
	return math.Round(val*shift) / shift
}

func GetGradeColor(grade string) string {
	switch grade {
	case "A+":
		return "#10b981"
	case "A":
		return "#34d399"
	case "B":
		return "#fbbf24"
	case "C":
		return "#f97316"
	case "D":
		return "#ef4444"
	default:
		return "#991b1b"
	}
}
