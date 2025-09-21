package entity

import (
	"fmt"
	"time"
)

// HardwareSystem VLM硬件系统管理
type HardwareSystem struct {
	ID                string                    `json:"id" gorm:"primaryKey"`
	VLMSystemID       string                    `json:"vlm_system_id"`       // 关联的VLM系统ID
	LEDDisplays       []LEDDisplay              `json:"led_displays"`        // LED显示系统
	OpticGratings     []OpticGrating            `json:"optic_gratings"`      // 光栅定位系统
	SensorArray       []Sensor                  `json:"sensor_array"`        // 传感器阵列
	ControllerStatus  ControllerStatus          `json:"controller_status"`   // 控制器状态
	CalibrationData   CalibrationData           `json:"calibration_data"`    // 校准数据
	UpdatedAt         time.Time                 `json:"updated_at"`
}

// LEDDisplay LED显示系统
type LEDDisplay struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	Type            LEDDisplayType     `json:"type"`                // 显示类型
	Position        HardwarePosition   `json:"position"`            // 位置
	Status          HardwareStatus     `json:"status"`              // 状态
	CurrentContent  DisplayContent     `json:"current_content"`     // 当前显示内容
	Brightness      int                `json:"brightness"`          // 亮度 (0-100)
	ColorMode       ColorMode          `json:"color_mode"`          // 颜色模式
	Features        LEDFeatures        `json:"features"`            // 功能特性
	LastUpdate      time.Time          `json:"last_update"`
}

// LEDDisplayType LED显示类型
type LEDDisplayType string

const (
	LEDTypePosition    LEDDisplayType = "position"     // 位置指示
	LEDTypeStatus      LEDDisplayType = "status"       // 状态显示
	LEDTypeGuidance    LEDDisplayType = "guidance"     // 操作引导
	LEDTypeInformation LEDDisplayType = "information"  // 信息显示
	LEDTypeWarning     LEDDisplayType = "warning"      // 警告显示
)

// HardwarePosition 硬件位置
type HardwarePosition struct {
	Zone     string  `json:"zone"`      // 区域（如：exit_upper, exit_lower, slot_1）
	X        float64 `json:"x"`         // X坐标
	Y        float64 `json:"y"`         // Y坐标
	Z        float64 `json:"z"`         // Z坐标
	Rotation float64 `json:"rotation"`  // 旋转角度
}

// HardwareStatus 硬件状态
type HardwareStatus string

const (
	HWStatusOnline     HardwareStatus = "online"      // 在线
	HWStatusOffline    HardwareStatus = "offline"     // 离线
	HWStatusError      HardwareStatus = "error"       // 错误
	HWStatusCalibrating HardwareStatus = "calibrating" // 校准中
	HWStatusMaintenance HardwareStatus = "maintenance" // 维护
)

// DisplayContent 显示内容
type DisplayContent struct {
	Type        ContentType             `json:"type"`         // 内容类型
	Text        string                  `json:"text"`         // 文本内容
	Color       RGBColor                `json:"color"`        // 颜色
	BlinkRate   int                     `json:"blink_rate"`   // 闪烁频率
	Pattern     DisplayPattern          `json:"pattern"`      // 显示模式
	Icon        string                  `json:"icon"`         // 图标
	Priority    int                     `json:"priority"`     // 优先级
	Duration    int                     `json:"duration"`     // 显示时长(秒)
	Metadata    map[string]interface{}  `json:"metadata"`     // 额外数据
}

// ContentType 内容类型
type ContentType string

const (
	ContentTypeText      ContentType = "text"       // 文本
	ContentTypeIcon      ContentType = "icon"       // 图标
	ContentTypeProgress  ContentType = "progress"   // 进度条
	ContentTypeAnimation ContentType = "animation"  // 动画
	ContentTypeQRCode    ContentType = "qrcode"     // 二维码
)

// RGBColor RGB颜色
type RGBColor struct {
	R int `json:"r"` // 红色 (0-255)
	G int `json:"g"` // 绿色 (0-255)
	B int `json:"b"` // 蓝色 (0-255)
}

// DisplayPattern 显示模式
type DisplayPattern string

const (
	PatternSolid    DisplayPattern = "solid"     // 常亮
	PatternBlink    DisplayPattern = "blink"     // 闪烁
	PatternFade     DisplayPattern = "fade"      // 渐变
	PatternScroll   DisplayPattern = "scroll"    // 滚动
	PatternBreathing DisplayPattern = "breathing" // 呼吸
)

// ColorMode 颜色模式
type ColorMode string

const (
	ColorModeRGB       ColorMode = "rgb"        // RGB模式
	ColorModeMonochrome ColorMode = "monochrome" // 单色模式
	ColorModeThematic  ColorMode = "thematic"   // 主题模式
)

// LEDFeatures LED功能特性
type LEDFeatures struct {
	SupportMultiColor   bool   `json:"support_multi_color"`   // 支持多色
	SupportAnimation    bool   `json:"support_animation"`     // 支持动画
	SupportCustomPattern bool  `json:"support_custom_pattern"` // 支持自定义模式
	MaxBrightness       int    `json:"max_brightness"`        // 最大亮度
	Resolution          string `json:"resolution"`            // 分辨率
}

// OpticGrating 光栅定位系统
type OpticGrating struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	Type            GratingType        `json:"type"`               // 光栅类型
	Position        HardwarePosition   `json:"position"`           // 位置
	Status          HardwareStatus     `json:"status"`             // 状态
	MeasurementRange MeasurementRange   `json:"measurement_range"`  // 测量范围
	Accuracy        float64            `json:"accuracy"`           // 精度(mm)
	CurrentReading  GratingReading     `json:"current_reading"`    // 当前读数
	Configuration   GratingConfig      `json:"configuration"`      // 配置
	CalibrationData GratingCalibration `json:"calibration_data"`   // 校准数据
	LastUpdate      time.Time          `json:"last_update"`
}

// GratingType 光栅类型
type GratingType string

const (
	GratingTypeHeight    GratingType = "height"     // 高度测量
	GratingTypePosition  GratingType = "position"   // 位置测量
	GratingTypeProximity GratingType = "proximity"  // 接近检测
	GratingTypeSafety    GratingType = "safety"     // 安全防护
)

// MeasurementRange 测量范围
type MeasurementRange struct {
	MinValue float64 `json:"min_value"` // 最小值(mm)
	MaxValue float64 `json:"max_value"` // 最大值(mm)
	Unit     string  `json:"unit"`      // 单位
}

// GratingReading 光栅读数
type GratingReading struct {
	Value         float64                `json:"value"`          // 数值
	Unit          string                 `json:"unit"`           // 单位
	Confidence    float64                `json:"confidence"`     // 置信度
	Temperature   float64                `json:"temperature"`    // 环境温度
	TrayReference *TrayReference         `json:"tray_reference,omitempty"` // 托盘参考
	Timestamp     time.Time              `json:"timestamp"`      // 时间戳
}

// TrayReference 托盘参考信息
type TrayReference struct {
	TrayID        string  `json:"tray_id"`         // 参考托盘ID
	TrayHeight    float64 `json:"tray_height"`     // 托盘高度
	ContentHeight float64 `json:"content_height"`  // 内容高度
	TotalHeight   float64 `json:"total_height"`    // 总高度
	IsAtExit      bool    `json:"is_at_exit"`      // 是否在出口
}

// GratingConfig 光栅配置
type GratingConfig struct {
	SamplingRate     int     `json:"sampling_rate"`      // 采样率(Hz)
	AveragingWindow  int     `json:"averaging_window"`   // 平均窗口
	ThresholdLevels  []float64 `json:"threshold_levels"` // 阈值级别
	AutoCalibration  bool    `json:"auto_calibration"`   // 自动校准
	TemperatureComp  bool    `json:"temperature_comp"`   // 温度补偿
}

// GratingCalibration 光栅校准数据
type GratingCalibration struct {
	ReferenceHeight  float64                `json:"reference_height"`   // 参考高度
	CalibrationDate  time.Time              `json:"calibration_date"`   // 校准日期
	CalibrationPoints []CalibrationPoint    `json:"calibration_points"` // 校准点
	TemperatureOffset float64              `json:"temperature_offset"` // 温度偏移
	LinearityError   float64               `json:"linearity_error"`    // 线性误差
}

// CalibrationPoint 校准点
type CalibrationPoint struct {
	ReferenceValue float64   `json:"reference_value"` // 参考值
	MeasuredValue  float64   `json:"measured_value"`  // 测量值
	Error          float64   `json:"error"`           // 误差
	Timestamp      time.Time `json:"timestamp"`       // 时间戳
}

// Sensor 传感器
type Sensor struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Type        SensorType     `json:"type"`        // 传感器类型
	Position    HardwarePosition `json:"position"`  // 位置
	Status      HardwareStatus `json:"status"`      // 状态
	Value       SensorValue    `json:"value"`       // 当前值
	Thresholds  SensorThresholds `json:"thresholds"` // 阈值设置
	LastUpdate  time.Time      `json:"last_update"`
}

// SensorType 传感器类型
type SensorType string

const (
	SensorTypeTemperature SensorType = "temperature" // 温度
	SensorTypeHumidity    SensorType = "humidity"    // 湿度
	SensorTypeVibration   SensorType = "vibration"   // 振动
	SensorTypePressure    SensorType = "pressure"    // 压力
	SensorTypeProximity   SensorType = "proximity"   // 接近
	SensorTypeWeight      SensorType = "weight"      // 重量
)

// SensorValue 传感器值
type SensorValue struct {
	Value     float64   `json:"value"`     // 数值
	Unit      string    `json:"unit"`      // 单位
	Quality   float64   `json:"quality"`   // 数据质量
	Timestamp time.Time `json:"timestamp"` // 时间戳
}

// SensorThresholds 传感器阈值
type SensorThresholds struct {
	WarningMin  float64 `json:"warning_min"`  // 警告下限
	WarningMax  float64 `json:"warning_max"`  // 警告上限
	CriticalMin float64 `json:"critical_min"` // 严重下限
	CriticalMax float64 `json:"critical_max"` // 严重上限
}

// ControllerStatus 控制器状态
type ControllerStatus struct {
	PLCConnected      bool               `json:"plc_connected"`       // PLC连接状态
	LEDControllerOK   bool               `json:"led_controller_ok"`   // LED控制器状态
	GratingControllerOK bool             `json:"grating_controller_ok"` // 光栅控制器状态
	SystemTemperature float64            `json:"system_temperature"`  // 系统温度
	PowerStatus       PowerStatus        `json:"power_status"`        // 电源状态
	NetworkStatus     NetworkStatus      `json:"network_status"`      // 网络状态
	LastHeartbeat     time.Time          `json:"last_heartbeat"`      // 最后心跳
}

// PowerStatus 电源状态
type PowerStatus struct {
	MainPower    bool    `json:"main_power"`     // 主电源
	BackupPower  bool    `json:"backup_power"`   // 备用电源
	BatteryLevel float64 `json:"battery_level"`  // 电池电量
	Voltage      float64 `json:"voltage"`        // 电压
}

// NetworkStatus 网络状态
type NetworkStatus struct {
	Connected    bool    `json:"connected"`     // 连接状态
	SignalStrength float64 `json:"signal_strength"` // 信号强度
	Latency      int     `json:"latency"`       // 延迟(ms)
	PacketLoss   float64 `json:"packet_loss"`   // 丢包率
}

// CalibrationData 校准数据
type CalibrationData struct {
	LastCalibration    time.Time              `json:"last_calibration"`    // 最后校准时间
	CalibrationStatus  CalibrationStatus      `json:"calibration_status"`  // 校准状态
	LEDCalibration     LEDCalibrationData     `json:"led_calibration"`     // LED校准
	GratingCalibration []GratingCalibration   `json:"grating_calibration"` // 光栅校准
	NextCalibrationDue time.Time              `json:"next_calibration_due"` // 下次校准时间
}

// CalibrationStatus 校准状态
type CalibrationStatus string

const (
	CalibrationStatusValid    CalibrationStatus = "valid"     // 有效
	CalibrationStatusExpired  CalibrationStatus = "expired"   // 过期
	CalibrationStatusRequired CalibrationStatus = "required"  // 需要校准
	CalibrationStatusError    CalibrationStatus = "error"     // 错误
)

// LEDCalibrationData LED校准数据
type LEDCalibrationData struct {
	ColorAccuracy    float64   `json:"color_accuracy"`     // 颜色精度
	BrightnessLinear float64   `json:"brightness_linear"`  // 亮度线性度
	CalibrationDate  time.Time `json:"calibration_date"`   // 校准日期
}

// 业务方法

// UpdateLEDDisplay 更新LED显示内容
func (h *HardwareSystem) UpdateLEDDisplay(displayID string, content DisplayContent) error {
	for i, display := range h.LEDDisplays {
		if display.ID == displayID {
			h.LEDDisplays[i].CurrentContent = content
			h.LEDDisplays[i].LastUpdate = time.Now()
			h.UpdatedAt = time.Now()
			return nil
		}
	}
	return nil
}

// GetHeightMeasurement 获取高度测量值（基于出口托盘参考）
func (h *HardwareSystem) GetHeightMeasurement(exitPosition string) (*GratingReading, error) {
	for _, grating := range h.OpticGratings {
		if grating.Position.Zone == exitPosition && grating.Type == GratingTypeHeight {
			return &grating.CurrentReading, nil
		}
	}
	return nil, nil
}

// DisplayTrayGuidance 显示托盘操作引导
func (h *HardwareSystem) DisplayTrayGuidance(trayID string, operation string, position string) error {
	// 找到相应位置的LED显示
	for i, display := range h.LEDDisplays {
		if display.Type == LEDTypeGuidance && display.Position.Zone == position {
			content := DisplayContent{
				Type:     ContentTypeText,
				Text:     fmt.Sprintf("托盘%s-%s", trayID, operation),
				Color:    RGBColor{R: 0, G: 255, B: 0}, // 绿色
				Pattern:  PatternBlink,
				Priority: 5,
				Duration: 30,
			}

			h.LEDDisplays[i].CurrentContent = content
			h.LEDDisplays[i].LastUpdate = time.Now()
			h.UpdatedAt = time.Now()
			return nil
		}
	}
	return nil
}

// MeasureContentHeight 测量货物高度（基于托盘参考）
func (h *HardwareSystem) MeasureContentHeight(referenceTrayID string) (*TrayReference, error) {
	for _, grating := range h.OpticGratings {
		if grating.Type == GratingTypeHeight && grating.Status == HWStatusOnline {
			reading := grating.CurrentReading

			if reading.TrayReference != nil && reading.TrayReference.TrayID == referenceTrayID {
				return reading.TrayReference, nil
			}
		}
	}
	return nil, nil
}

// CalibrateHeightSensor 校准高度传感器
func (h *HardwareSystem) CalibrateHeightSensor(gratingID string, referenceHeight float64) error {
	for i, grating := range h.OpticGratings {
		if grating.ID == gratingID && grating.Type == GratingTypeHeight {
			// 添加校准点
			calibrationPoint := CalibrationPoint{
				ReferenceValue: referenceHeight,
				MeasuredValue:  grating.CurrentReading.Value,
				Error:          grating.CurrentReading.Value - referenceHeight,
				Timestamp:      time.Now(),
			}

			h.OpticGratings[i].CalibrationData.CalibrationPoints =
				append(h.OpticGratings[i].CalibrationData.CalibrationPoints, calibrationPoint)
			h.OpticGratings[i].CalibrationData.CalibrationDate = time.Now()

			h.UpdatedAt = time.Now()
			return nil
		}
	}
	return nil
}

// ShowWarning 显示警告信息
func (h *HardwareSystem) ShowWarning(message string, priority int) error {
	for i, display := range h.LEDDisplays {
		if display.Type == LEDTypeWarning {
			content := DisplayContent{
				Type:     ContentTypeText,
				Text:     message,
				Color:    RGBColor{R: 255, G: 0, B: 0}, // 红色
				Pattern:  PatternBlink,
				Priority: priority,
				Duration: 60,
			}

			h.LEDDisplays[i].CurrentContent = content
			h.LEDDisplays[i].LastUpdate = time.Now()
			h.UpdatedAt = time.Now()
		}
	}
	return nil
}

// GetSystemHealth 获取硬件系统健康状态
func (h *HardwareSystem) GetSystemHealth() map[string]interface{} {
	return map[string]interface{}{
		"plc_connected":        h.ControllerStatus.PLCConnected,
		"led_controller_ok":    h.ControllerStatus.LEDControllerOK,
		"grating_controller_ok": h.ControllerStatus.GratingControllerOK,
		"system_temperature":   h.ControllerStatus.SystemTemperature,
		"calibration_status":   h.CalibrationData.CalibrationStatus,
		"total_led_displays":   len(h.LEDDisplays),
		"total_gratings":       len(h.OpticGratings),
		"online_sensors":       h.getOnlineSensorCount(),
	}
}

// 获取在线传感器数量
func (h *HardwareSystem) getOnlineSensorCount() int {
	count := 0
	for _, sensor := range h.SensorArray {
		if sensor.Status == HWStatusOnline {
			count++
		}
	}
	return count
}