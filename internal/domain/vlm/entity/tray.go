package entity

import (
	"fmt"
	"time"
)

// Tray 托盘聚合根
type Tray struct {
	ID           string           `json:"id" gorm:"primaryKey"`
	Code         string           `json:"code"`          // 托盘编码
	Name         string           `json:"name"`          // 托盘名称
	Type         TrayType         `json:"type"`          // 托盘类型
	Specification TraySpec        `json:"specification"` // 规格信息
	Status       TrayStatus       `json:"status"`        // 托盘状态

	// 位置信息
	CurrentSlotID *string         `json:"current_slot_id,omitempty"` // 当前槽位ID
	LastPosition  *Position       `json:"last_position,omitempty"`   // 上次位置

	// 库位管理
	StorageUnits  []StorageUnit   `json:"storage_units"`  // 存储单元
	Configuration TrayConfig      `json:"configuration"`  // 托盘配置

	// 安全和控制
	SecurityLevel SecurityLevel   `json:"security_level"` // 安全级别
	AccessControl AccessControl   `json:"access_control"` // 访问控制

	// 系统信息
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// TrayType 托盘类型
type TrayType string

const (
	TrayTypeBasic           TrayType = "basic"            // 普通托盘（整托盘作为一个库位）
	TrayTypeLaserPositioned TrayType = "laser_positioned" // 激光定位托盘（多库位精准控制）
	TrayTypeSecuredGrid     TrayType = "secured_grid"     // 带锁储物格托盘
	TrayTypeEmpty           TrayType = "empty"            // 空托盘（用于料盒组装）
	TrayTypeTemporary       TrayType = "temporary"        // 临时托盘（自动组装）
)

// TrayStatus 托盘状态
type TrayStatus string

const (
	TrayStatusActive      TrayStatus = "active"       // 活跃
	TrayStatusInTransit   TrayStatus = "in_transit"   // 运输中
	TrayStatusAtExit      TrayStatus = "at_exit"      // 在出口
	TrayStatusMaintenance TrayStatus = "maintenance"  // 维护中
	TrayStatusLocked      TrayStatus = "locked"       // 锁定
	TrayStatusEmpty       TrayStatus = "empty"        // 空托盘
	TrayStatusAssembling  TrayStatus = "assembling"   // 组装中
)

// TraySpec 托盘规格
type TraySpec struct {
	Width         int    `json:"width"`          // 宽度(mm)
	Height        int    `json:"height"`         // 高度(mm)
	Thickness     int    `json:"thickness"`      // 厚度(mm)
	Material      string `json:"material"`       // 材质
	LoadCapacity  int    `json:"load_capacity"`  // 承重能力(kg)
	MaxItems      int    `json:"max_items"`      // 最大物品数量
}

// Position 位置信息
type Position struct {
	X         float64   `json:"x"`          // X坐标
	Y         float64   `json:"y"`          // Y坐标
	Z         float64   `json:"z"`          // Z坐标
	Level     int       `json:"level"`      // 层级
	Timestamp time.Time `json:"timestamp"`  // 位置更新时间
}

// StorageUnit 存储单元（库位）
type StorageUnit struct {
	ID          string              `json:"id"`           // 库位ID
	Code        string              `json:"code"`         // 库位编码
	Position    UnitPosition        `json:"position"`     // 在托盘上的位置
	Dimensions  UnitDimensions      `json:"dimensions"`   // 尺寸
	Status      StorageUnitStatus   `json:"status"`       // 状态
	Content     *StorageContent     `json:"content,omitempty"` // 存储内容
	Security    UnitSecurity        `json:"security"`     // 安全设置
	LaserPoints []LaserPoint        `json:"laser_points,omitempty"` // 激光定位点
	UpdatedAt   time.Time           `json:"updated_at"`
}

// StorageUnitStatus 存储单元状态
type StorageUnitStatus string

const (
	UnitStatusEmpty     StorageUnitStatus = "empty"     // 空
	UnitStatusOccupied  StorageUnitStatus = "occupied"  // 占用
	UnitStatusReserved  StorageUnitStatus = "reserved"  // 预留
	UnitStatusLocked    StorageUnitStatus = "locked"    // 锁定
	UnitStatusError     StorageUnitStatus = "error"     // 错误
)

// UnitPosition 库位在托盘上的位置
type UnitPosition struct {
	X        int    `json:"x"`         // X偏移
	Y        int    `json:"y"`         // Y偏移
	Rotation int    `json:"rotation"`  // 旋转角度
	GridRow  int    `json:"grid_row"`  // 网格行
	GridCol  int    `json:"grid_col"`  // 网格列
}

// UnitDimensions 库位尺寸
type UnitDimensions struct {
	Width  int `json:"width"`  // 宽度
	Height int `json:"height"` // 高度
	Depth  int `json:"depth"`  // 深度
}

// StorageContent 存储内容
type StorageContent struct {
	ItemID      string                 `json:"item_id"`       // 物品ID
	ItemCode    string                 `json:"item_code"`     // 物品编码
	ItemName    string                 `json:"item_name"`     // 物品名称
	Quantity    int                    `json:"quantity"`      // 数量
	Capacity    int                    `json:"capacity"`      // 容量
	Properties  map[string]interface{} `json:"properties"`    // 物品属性
	StoredAt    time.Time              `json:"stored_at"`     // 存储时间
	ExpiryDate  *time.Time             `json:"expiry_date,omitempty"` // 到期时间
}

// UnitSecurity 库位安全设置
type UnitSecurity struct {
	RequiresLock   bool      `json:"requires_lock"`    // 是否需要锁
	LockStatus     LockStatus `json:"lock_status"`     // 锁状态
	HasCover       bool      `json:"has_cover"`        // 是否有盖子
	CoverStatus    CoverStatus `json:"cover_status"`   // 盖子状态
	AccessLevel    int       `json:"access_level"`     // 访问级别
	LastUnlocked   *time.Time `json:"last_unlocked,omitempty"` // 最后解锁时间
}

// LockStatus 锁状态
type LockStatus string

const (
	LockStatusUnlocked LockStatus = "unlocked" // 解锁
	LockStatusLocked   LockStatus = "locked"   // 锁定
	LockStatusError    LockStatus = "error"    // 错误
)

// CoverStatus 盖子状态
type CoverStatus string

const (
	CoverStatusOpen   CoverStatus = "open"   // 打开
	CoverStatusClosed CoverStatus = "closed" // 关闭
	CoverStatusError  CoverStatus = "error"  // 错误
)

// LaserPoint 激光定位点
type LaserPoint struct {
	ID          string  `json:"id"`
	X           float64 `json:"x"`           // 精确X坐标
	Y           float64 `json:"y"`           // 精确Y坐标
	Calibrated  bool    `json:"calibrated"`  // 是否已校准
	Accuracy    float64 `json:"accuracy"`    // 精度(mm)
	LastUpdated time.Time `json:"last_updated"`
}

// TrayConfig 托盘配置
type TrayConfig struct {
	GridLayout       *GridLayout    `json:"grid_layout,omitempty"`        // 网格布局
	LaserConfig      *LaserConfig   `json:"laser_config,omitempty"`       // 激光配置
	SecurityConfig   *SecurityConfig `json:"security_config,omitempty"`   // 安全配置
	AssemblyConfig   *AssemblyConfig `json:"assembly_config,omitempty"`   // 组装配置
}

// GridLayout 网格布局
type GridLayout struct {
	Rows         int            `json:"rows"`          // 行数
	Columns      int            `json:"columns"`       // 列数
	CellWidth    int            `json:"cell_width"`    // 单元格宽度
	CellHeight   int            `json:"cell_height"`   // 单元格高度
	IrregularUnits []IrregularUnit `json:"irregular_units,omitempty"` // 不规则单元
}

// IrregularUnit 不规则存储单元
type IrregularUnit struct {
	ID       string    `json:"id"`
	Vertices []Point2D `json:"vertices"`  // 顶点坐标
	Area     float64   `json:"area"`      // 面积
}

// Point2D 二维点
type Point2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// LaserConfig 激光配置
type LaserConfig struct {
	Enabled        bool    `json:"enabled"`         // 是否启用
	Precision      float64 `json:"precision"`       // 精度
	CalibrationRequired bool `json:"calibration_required"` // 是否需要校准
	AutoCalibration bool   `json:"auto_calibration"` // 自动校准
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	DefaultLocked     bool   `json:"default_locked"`      // 默认锁定
	AutoLockTimeout   int    `json:"auto_lock_timeout"`   // 自动锁定超时(秒)
	RequireManualUnlock bool `json:"require_manual_unlock"` // 需要手动解锁
}

// AssemblyConfig 组装配置
type AssemblyConfig struct {
	AllowMaterialBoxes bool              `json:"allow_material_boxes"` // 允许料盒
	MaxMaterialBoxes   int               `json:"max_material_boxes"`   // 最大料盒数
	AssemblyRules      []AssemblyRule    `json:"assembly_rules"`       // 组装规则
}

// AssemblyRule 组装规则
type AssemblyRule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Conditions  map[string]interface{} `json:"conditions"`  // 条件
	Action      string                 `json:"action"`      // 动作
	Priority    int                    `json:"priority"`    // 优先级
}

// AccessControl 访问控制
type AccessControl struct {
	RequiredPermissions []string  `json:"required_permissions"` // 需要的权限
	AllowedUsers        []string  `json:"allowed_users"`        // 允许的用户
	AllowedRoles        []string  `json:"allowed_roles"`        // 允许的角色
	LastAccess          *time.Time `json:"last_access,omitempty"` // 最后访问时间
}

// 业务方法

// GetAvailableUnits 获取可用的存储单元
func (t *Tray) GetAvailableUnits() []StorageUnit {
	var available []StorageUnit
	for _, unit := range t.StorageUnits {
		if unit.Status == UnitStatusEmpty {
			available = append(available, unit)
		}
	}
	return available
}

// GetOccupiedUnits 获取已占用的存储单元
func (t *Tray) GetOccupiedUnits() []StorageUnit {
	var occupied []StorageUnit
	for _, unit := range t.StorageUnits {
		if unit.Status == UnitStatusOccupied {
			occupied = append(occupied, unit)
		}
	}
	return occupied
}

// CalculateOccupancyRate 计算占用率
func (t *Tray) CalculateOccupancyRate() float64 {
	if len(t.StorageUnits) == 0 {
		return 0.0
	}

	occupied := len(t.GetOccupiedUnits())
	return float64(occupied) / float64(len(t.StorageUnits)) * 100
}

// CanStoreItem 检查是否可以存储物品
func (t *Tray) CanStoreItem(itemSize UnitDimensions, requiredSecurity SecurityLevel) (bool, *StorageUnit) {
	for _, unit := range t.StorageUnits {
		if unit.Status == UnitStatusEmpty &&
		   unit.Dimensions.Width >= itemSize.Width &&
		   unit.Dimensions.Height >= itemSize.Height &&
		   unit.Dimensions.Depth >= itemSize.Depth {

			// 检查安全级别
			if t.SecurityLevel >= requiredSecurity {
				return true, &unit
			}
		}
	}
	return false, nil
}

// StoreItem 存储物品到指定单元
func (t *Tray) StoreItem(unitID string, content StorageContent) error {
	for i, unit := range t.StorageUnits {
		if unit.ID == unitID {
			if unit.Status != UnitStatusEmpty {
				return fmt.Errorf("storage unit %s is not empty", unitID)
			}

			// 更新存储单元
			t.StorageUnits[i].Status = UnitStatusOccupied
			t.StorageUnits[i].Content = &content
			t.StorageUnits[i].UpdatedAt = time.Now()

			t.UpdatedAt = time.Now()
			return nil
		}
	}

	return fmt.Errorf("storage unit %s not found", unitID)
}

// RemoveItem 从指定单元移除物品
func (t *Tray) RemoveItem(unitID string) (*StorageContent, error) {
	for i, unit := range t.StorageUnits {
		if unit.ID == unitID {
			if unit.Status != UnitStatusOccupied {
				return nil, fmt.Errorf("storage unit %s is not occupied", unitID)
			}

			content := unit.Content

			// 清空存储单元
			t.StorageUnits[i].Status = UnitStatusEmpty
			t.StorageUnits[i].Content = nil
			t.StorageUnits[i].UpdatedAt = time.Now()

			t.UpdatedAt = time.Now()
			return content, nil
		}
	}

	return nil, fmt.Errorf("storage unit %s not found", unitID)
}

// UnlockUnit 解锁存储单元
func (t *Tray) UnlockUnit(unitID string, userID string) error {
	for i, unit := range t.StorageUnits {
		if unit.ID == unitID {
			if !unit.Security.RequiresLock {
				return nil // 不需要锁，直接成功
			}

			// 检查访问权限
			if !t.hasAccess(userID) {
				return fmt.Errorf("user %s does not have access to unlock unit %s", userID, unitID)
			}

			// 解锁
			t.StorageUnits[i].Security.LockStatus = LockStatusUnlocked
			now := time.Now()
			t.StorageUnits[i].Security.LastUnlocked = &now
			t.StorageUnits[i].UpdatedAt = time.Now()

			t.UpdatedAt = time.Now()
			return nil
		}
	}

	return fmt.Errorf("storage unit %s not found", unitID)
}

// 检查用户访问权限
func (t *Tray) hasAccess(userID string) bool {
	// 检查用户是否在允许列表中
	for _, allowedUser := range t.AccessControl.AllowedUsers {
		if allowedUser == userID {
			return true
		}
	}

	// 这里可以添加更复杂的权限检查逻辑
	return false
}

// UpdatePosition 更新托盘位置
func (t *Tray) UpdatePosition(position Position) {
	t.LastPosition = &position
	t.UpdatedAt = time.Now()
}

// IsLaserPositioned 检查是否为激光定位托盘
func (t *Tray) IsLaserPositioned() bool {
	return t.Type == TrayTypeLaserPositioned
}

// IsSecured 检查是否为安全托盘
func (t *Tray) IsSecured() bool {
	return t.Type == TrayTypeSecuredGrid || t.SecurityLevel == SecurityLevelHigh
}

// IsEmpty 检查是否为空托盘
func (t *Tray) IsEmpty() bool {
	return t.Type == TrayTypeEmpty || len(t.GetOccupiedUnits()) == 0
}

// GetTotalCapacity 获取总容量
func (t *Tray) GetTotalCapacity() int {
	if t.Type == TrayTypeBasic {
		return 1 // 整个托盘作为一个单元
	}
	return len(t.StorageUnits)
}