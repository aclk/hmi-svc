package entity

import (
	"time"
)

// Laser 激光配置实体
type Laser struct {
	ID             uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	LaserIP        string     `gorm:"not null" json:"laser_ip"`
	LaserPort      string     `gorm:"default:'8080'" json:"laser_port"`
	BottomDistance int        `gorm:"default:0" json:"bottom_distance"`
	TopDistance    int        `gorm:"default:0" json:"top_distance"`
	MibuZ          int        `gorm:"default:0" json:"mibu_z"`
	TopMibuZ       int        `gorm:"default:0" json:"top_mibu_z"`
	DibuX          int        `gorm:"default:0" json:"dibu_x"`
	DibuY          int        `gorm:"default:0" json:"dibu_y"`
	DibuMibuX      int        `gorm:"default:0" json:"dibu_mibu_x"`
	DibuMibuY      int        `gorm:"default:0" json:"dibu_mibu_y"`
	TopBuMibuX     int        `gorm:"default:0" json:"top_bu_mibu_x"`
	TopBuMibuY     int        `gorm:"default:0" json:"top_bu_mibu_y"`
	TrayX          int        `gorm:"default:0" json:"tray_x"`
	TrayY          int        `gorm:"default:0" json:"tray_y"`
	TrayZ          int        `gorm:"default:0" json:"tray_z"`
	CreatedTime    *time.Time `json:"created_time"`
	UpdatedTime    *time.Time `json:"updated_time"`
	CreatedBy      string     `gorm:"size:255;default:'system'" json:"created_by"`
	UpdatedBy      string     `gorm:"size:255;default:'system'" json:"updated_by"`
}

// TableName 指定表名
func (Laser) TableName() string {
	return "laser"
}

// GetEndpoint 获取激光系统连接端点
func (l *Laser) GetEndpoint() string {
	if l.LaserIP != "" && l.LaserPort != "" {
		return l.LaserIP + ":" + l.LaserPort
	}
	return l.LaserIP
}

// GetDistanceRange 获取距离范围
func (l *Laser) GetDistanceRange() (bottom, top int) {
	return l.BottomDistance, l.TopDistance
}

// GetTrayPosition 获取托盘位置
func (l *Laser) GetTrayPosition() (x, y, z int) {
	return l.TrayX, l.TrayY, l.TrayZ
}