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
		location         string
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
			location:         "南昌",
			expectZero:       true,
		},
		{
			name:             "出库水分大于入库 - 应返回0",
			initialMoisture:  15.0,
			finalMoisture:    20.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      5.0,
			location:         "青岛",
			expectZero:       true,
		},
		{
			name:             "入机重量为0 - 应返回0",
			initialMoisture:  25.0,
			finalMoisture:    15.0,
			powerConsumption: 100.0,
			inputWeight:      0.0,
			dryingHours:      5.0,
			location:         "南昌",
			expectZero:       true,
		},
		{
			name:             "烘干时长为0 - 应返回0",
			initialMoisture:  25.0,
			finalMoisture:    15.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      0.0,
			location:         "青岛",
			expectZero:       true,
		},
		{
			name:             "初始水分为0 - 应返回0",
			initialMoisture:  0.0,
			finalMoisture:    15.0,
			powerConsumption: 100.0,
			inputWeight:      10.0,
			dryingHours:      5.0,
			location:         "南昌",
			expectZero:       true,
		},
		{
			name:             "南昌-正常数据",
			initialMoisture:  24.5,
			finalMoisture:    13.5,
			powerConsumption: 420.0,
			inputWeight:      28.5,
			dryingHours:      8.5,
			location:         "南昌",
			expectNaN:        false,
		},
		{
			name:             "青岛-正常数据",
			initialMoisture:  24.5,
			finalMoisture:    13.5,
			powerConsumption: 420.0,
			inputWeight:      28.5,
			dryingHours:      8.5,
			location:         "青岛",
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
				tt.location,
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

			t.Logf("地点=%s, 结果: 品质系数=%v, 能耗等级=%v", tt.location, result.QualityFactor, result.EnergyGrade)
		})
	}
}

func TestLocationDifference(t *testing.T) {
	nanchangResult := CalculateQualityAndEnergy(24.5, 13.5, 420.0, 28.5, 8.5, "南昌")
	qingdaoResult := CalculateQualityAndEnergy(24.5, 13.5, 420.0, 28.5, 8.5, "青岛")

	t.Logf("南昌品质系数: %v", nanchangResult.QualityFactor)
	t.Logf("青岛品质系数: %v", qingdaoResult.QualityFactor)
	t.Logf("南昌能耗等级: %v", nanchangResult.EnergyGrade)
	t.Logf("青岛能耗等级: %v", qingdaoResult.EnergyGrade)

	if nanchangResult.QualityFactor <= qingdaoResult.QualityFactor {
		t.Errorf("南昌(湿润气候)的品质系数修正后应该高于青岛，实际 南昌=%v, 青岛=%v",
			nanchangResult.QualityFactor, qingdaoResult.QualityFactor)
	}

	paramsNanchang := GetLocationParams("南昌县")
	if paramsNanchang.QualityFactorBoost != 1.15 {
		t.Errorf("南昌地区参数匹配失败，期望 QualityFactorBoost=1.15，得到 %v", paramsNanchang.QualityFactorBoost)
	}

	paramsQingdao := GetLocationParams("青岛市黄岛区")
	if paramsQingdao.QualityFactorBoost != 1.0 {
		t.Errorf("青岛地区参数匹配失败，期望 QualityFactorBoost=1.0，得到 %v", paramsQingdao.QualityFactorBoost)
	}
}
