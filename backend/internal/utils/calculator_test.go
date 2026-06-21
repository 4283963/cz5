package utils

import (
	"math"
	"testing"
)

func TestCalculateQualityAndEnergy(t *testing.T) {
	tests := []struct {
		name             string
		initialMoisture  float64
		finalMoisture    float64
		powerConsumption float64
		inputWeight      float64
		dryingHours      float64
		expectNaN        bool
		expectZero       bool
	}{
		{
			name:             "水分相同 - 应返回0",
			initialMoisture:  20.0,
			finalMoisture:    20.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      5.0,
			expectZero:       true,
		},
		{
			name:             "出库水分大于入库 - 应返回0",
			initialMoisture:  15.0,
			finalMoisture:    20.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      5.0,
			expectZero:       true,
		},
		{
			name:             "入机重量为0 - 应返回0",
			initialMoisture:  25.0,
			finalMoisture:    15.0,
			powerConsumption: 100.0,
			inputWeight:      0.0,
			dryingHours:      5.0,
			expectZero:       true,
		},
		{
			name:             "烘干时长为0 - 应返回0",
			initialMoisture:  25.0,
			finalMoisture:    15.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      0.0,
			expectZero:       true,
		},
		{
			name:             "初始水分为0 - 应返回0",
			initialMoisture:  0.0,
			finalMoisture:    15.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      5.0,
			expectZero:       true,
		},
		{
			name:             "正常数据 - 不应为NaN且不为0",
			initialMoisture:  24.5,
			finalMoisture:    13.5,
			powerConsumption: 420.0,
			inputWeight:      28.5,
			dryingHours:      8.5,
			expectNaN:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateQualityAndEnergy(
				tt.initialMoisture,
				tt.finalMoisture,
				tt.powerConsumption,
				tt.inputWeight,
				tt.dryingHours,
			)

			if math.IsNaN(result.QualityFactor) {
				t.Errorf("品质系数为 NaN！这是不允许的")
			}
			if math.IsInf(result.QualityFactor, 0) {
				t.Errorf("品质系数为 Inf！这是不允许的")
			}

			if tt.expectZero {
				if result.QualityFactor != 0 {
					t.Errorf("期望品质系数为0，但得到 %v", result.QualityFactor)
				}
				if result.EnergyGrade != "-" {
					t.Errorf("期望能耗等级为'-'，但得到 %v", result.EnergyGrade)
				}
			}

			if !tt.expectNaN && !tt.expectZero {
				if result.QualityFactor <= 0 {
					t.Errorf("期望品质系数>0，但得到 %v", result.QualityFactor)
				}
			}

			t.Logf("结果: 品质系数=%v, 能耗等级=%v", result.QualityFactor, result.EnergyGrade)
		})
	}
}
