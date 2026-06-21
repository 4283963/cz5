package models

import "time"

type Dryer struct {
	ID        int       `json:"id"`
	Name      string    `json:"name" binding:"required"`
	Model     string    `json:"model"`
	Location  string    `json:"location" binding:"required"`
	Capacity  float64   `json:"capacity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type OperationRecord struct {
	ID               int       `json:"id"`
	DryerID          int       `json:"dryer_id" binding:"required"`
	OperationDate    string    `json:"operation_date" binding:"required"`
	GrainType        string    `json:"grain_type" binding:"required"`
	InputWeight      float64   `json:"input_weight" binding:"required,gt=0"`
	DryingHours      float64   `json:"drying_hours" binding:"required,gt=0"`
	InitialMoisture  float64   `json:"initial_moisture" binding:"required,gt=0"`
	FinalMoisture    float64   `json:"final_moisture" binding:"required,gt=0"`
	PowerConsumption float64   `json:"power_consumption" binding:"required,gte=0"`
	QualityFactor    float64   `json:"quality_factor"`
	EnergyGrade      string    `json:"energy_grade"`
	Notes            string    `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	DryerName        string    `json:"dryer_name,omitempty"`
	DryerLocation    string    `json:"dryer_location,omitempty"`
}

type Statistics struct {
	DryerID           int     `json:"dryer_id"`
	DryerName         string  `json:"dryer_name"`
	DryerLocation     string  `json:"dryer_location"`
	TotalRecords      int     `json:"total_records"`
	TotalWeight       float64 `json:"total_weight"`
	TotalHours        float64 `json:"total_hours"`
	TotalPower        float64 `json:"total_power"`
	AvgQualityFactor  float64 `json:"avg_quality_factor"`
	AvgEnergyGrade    string  `json:"avg_energy_grade"`
	EnergyPerTon      float64 `json:"energy_per_ton"`
	MoistureReduction float64 `json:"moisture_reduction"`
}

type DateRange struct {
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}
