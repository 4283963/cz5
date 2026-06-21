package utils

import (
	"math"
	"strings"
)

type LocationParams struct {
	QualityFactorBoost  float64
	MoistureDiffWeight  float64
	EnergyWeight        float64
	HourPenalty         float64
	GradeThresholdBoost float64
	Description         string
}

var LocationParamMap = map[string]LocationParams{
	"南昌": {
		QualityFactorBoost:  1.15,
		MoistureDiffWeight:  1.0,
		EnergyWeight:        0.9,
		HourPenalty:         0.95,
		GradeThresholdBoost: 5.0,
		Description:         "南昌-南方湿润气候：高温高湿，烘干难度大，品质系数和能耗标准适当放宽",
	},
	"青岛": {
		QualityFactorBoost:  1.0,
		MoistureDiffWeight:  1.1,
		EnergyWeight:        1.0,
		HourPenalty:         1.0,
		GradeThresholdBoost: 0.0,
		Description:         "青岛-北方沿海气候：干燥凉爽，烘干条件较好，采用标准参数",
	},
}

func GetLocationParams(location string) LocationParams {
	for key, params := range LocationParamMap {
		if strings.Contains(location, key) {
			return params
		}
	}
	return LocationParams{
		QualityFactorBoost:  1.0,
		MoistureDiffWeight:  1.0,
		EnergyWeight:        1.0,
		HourPenalty:         1.0,
		GradeThresholdBoost: 0.0,
		Description:         "默认标准参数",
	}
}

type CalculationResult struct {
	QualityFactor float64
	EnergyGrade   string
	Location      string
}

func CalculateQualityAndEnergy(initialMoisture, finalMoisture, powerConsumption, inputWeight, dryingHours float64, location string) CalculationResult {
	params := GetLocationParams(location)

	if inputWeight <= 0 || dryingHours <= 0 || initialMoisture <= 0 || finalMoisture <= 0 {
		return CalculationResult{
			QualityFactor: 0,
			EnergyGrade:   "-",
			Location:      location,
		}
	}

	moistureDiff := initialMoisture - finalMoisture
	if moistureDiff <= 0 {
		return CalculationResult{
			QualityFactor: 0,
			EnergyGrade:   "-",
			Location:      location,
		}
	}

	weightedMoistureDiff := moistureDiff * params.MoistureDiffWeight

	moistureRemoval := inputWeight * weightedMoistureDiff / 100

	var energyEfficiency float64
	if powerConsumption > 0 {
		energyEfficiency = moistureRemoval / (powerConsumption * params.EnergyWeight)
	} else {
		energyEfficiency = moistureRemoval / 0.01
	}

	safeInputWeight := inputWeight
	if safeInputWeight < 0.0001 {
		safeInputWeight = 0.0001
	}
	weightedHours := (dryingHours * params.HourPenalty) / safeInputWeight

	qualityFactor := (weightedMoistureDiff * energyEfficiency * 10 * params.QualityFactorBoost) / (weightedHours + 0.1)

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
	energyGrade := calculateEnergyGrade(energyPerTon, qualityFactor, params.GradeThresholdBoost)

	return CalculationResult{
		QualityFactor: qualityFactor,
		EnergyGrade:   energyGrade,
		Location:      location,
	}
}

func calculateEnergyGrade(energyPerTon, qualityFactor, thresholdBoost float64) string {
	score := qualityFactor - energyPerTon*2

	switch {
	case score >= 85-thresholdBoost:
		return "A+"
	case score >= 75-thresholdBoost:
		return "A"
	case score >= 65-thresholdBoost:
		return "B"
	case score >= 55-thresholdBoost:
		return "C"
	case score >= 45-thresholdBoost:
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
