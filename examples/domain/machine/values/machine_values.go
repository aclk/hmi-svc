package values

import (
	"fmt"
	"strings"

	"go-backend/internal/shared/types"
)

// MachineName 机器名称值对象
type MachineName struct {
	value string
}

// NewMachineName 创建机器名称
func NewMachineName(value string) (MachineName, error) {
	name := MachineName{value: strings.TrimSpace(value)}
	if err := name.Validate(); err != nil {
		return MachineName{}, err
	}
	return name, nil
}

// Validate 验证机器名称
func (n MachineName) Validate() error {
	if n.value == "" {
		return fmt.Errorf("machine name cannot be empty")
	}
	if len(n.value) < 2 || len(n.value) > 50 {
		return fmt.Errorf("machine name must be between 2 and 50 characters")
	}
	return nil
}

// Value 获取值
func (n MachineName) Value() string {
	return n.value
}

// String 字符串表示
func (n MachineName) String() string {
	return n.value
}

// Equals 比较相等性
func (n MachineName) Equals(other types.ValueObject) bool {
	if otherName, ok := other.(MachineName); ok {
		return n.value == otherName.value
	}
	return false
}

// MachineType 机器类型值对象
type MachineType struct {
	value string
}

const (
	MachineTypeVerticalLift      = "vertical_lift"
	MachineTypeHorizontalCarousel = "horizontal_carousel"
	MachineTypeConveyor          = "conveyor"
	MachineTypeRobot             = "robot"
)

var validMachineTypes = map[string]bool{
	MachineTypeVerticalLift:      true,
	MachineTypeHorizontalCarousel: true,
	MachineTypeConveyor:          true,
	MachineTypeRobot:             true,
}

// NewMachineType 创建机器类型
func NewMachineType(value string) (MachineType, error) {
	machineType := MachineType{value: strings.TrimSpace(value)}
	if err := machineType.Validate(); err != nil {
		return MachineType{}, err
	}
	return machineType, nil
}

// Validate 验证机器类型
func (t MachineType) Validate() error {
	if t.value == "" {
		return fmt.Errorf("machine type cannot be empty")
	}
	if !validMachineTypes[t.value] {
		return fmt.Errorf("invalid machine type: %s", t.value)
	}
	return nil
}

// Value 获取值
func (t MachineType) Value() string {
	return t.value
}

// String 字符串表示
func (t MachineType) String() string {
	return t.value
}

// Equals 比较相等性
func (t MachineType) Equals(other types.ValueObject) bool {
	if otherType, ok := other.(MachineType); ok {
		return t.value == otherType.value
	}
	return false
}

// IsVerticalLift 是否为垂直升降机
func (t MachineType) IsVerticalLift() bool {
	return t.value == MachineTypeVerticalLift
}

// IsHorizontalCarousel 是否为水平旋转架
func (t MachineType) IsHorizontalCarousel() bool {
	return t.value == MachineTypeHorizontalCarousel
}

// Location 机器位置值对象
type Location struct {
	value string
}

// NewLocation 创建位置
func NewLocation(value string) (Location, error) {
	location := Location{value: strings.TrimSpace(value)}
	if err := location.Validate(); err != nil {
		return Location{}, err
	}
	return location, nil
}

// Validate 验证位置
func (l Location) Validate() error {
	if l.value == "" {
		return fmt.Errorf("location cannot be empty")
	}
	if len(l.value) < 2 || len(l.value) > 100 {
		return fmt.Errorf("location must be between 2 and 100 characters")
	}
	return nil
}

// Value 获取值
func (l Location) Value() string {
	return l.value
}

// String 字符串表示
func (l Location) String() string {
	return l.value
}

// Equals 比较相等性
func (l Location) Equals(other types.ValueObject) bool {
	if otherLocation, ok := other.(Location); ok {
		return l.value == otherLocation.value
	}
	return false
}

// MachineStatus 机器状态值对象
type MachineStatus struct {
	value string
}

const (
	MachineStatusStopped     = "stopped"
	MachineStatusRunning     = "running"
	MachineStatusMaintenance = "maintenance"
	MachineStatusError       = "error"
)

var validMachineStatuses = map[string]bool{
	MachineStatusStopped:     true,
	MachineStatusRunning:     true,
	MachineStatusMaintenance: true,
	MachineStatusError:       true,
}

// NewMachineStatus 创建机器状态
func NewMachineStatus(value string) (MachineStatus, error) {
	status := MachineStatus{value: strings.TrimSpace(value)}
	if err := status.Validate(); err != nil {
		return MachineStatus{}, err
	}
	return status, nil
}

// Validate 验证机器状态
func (s MachineStatus) Validate() error {
	if s.value == "" {
		return fmt.Errorf("machine status cannot be empty")
	}
	if !validMachineStatuses[s.value] {
		return fmt.Errorf("invalid machine status: %s", s.value)
	}
	return nil
}

// Value 获取值
func (s MachineStatus) Value() string {
	return s.value
}

// String 字符串表示
func (s MachineStatus) String() string {
	return s.value
}

// Equals 比较相等性
func (s MachineStatus) Equals(other types.ValueObject) bool {
	if otherStatus, ok := other.(MachineStatus); ok {
		return s.value == otherStatus.value
	}
	return false
}

// IsRunning 是否正在运行
func (s MachineStatus) IsRunning() bool {
	return s.value == MachineStatusRunning
}

// IsStopped 是否已停止
func (s MachineStatus) IsStopped() bool {
	return s.value == MachineStatusStopped
}

// IsError 是否有错误
func (s MachineStatus) IsError() bool {
	return s.value == MachineStatusError
}

// IsMaintenance 是否在维护
func (s MachineStatus) IsMaintenance() bool {
	return s.value == MachineStatusMaintenance
}

// Position 位置坐标值对象
type Position struct {
	x, y, z float64
}

// NewPosition 创建位置坐标
func NewPosition(x, y, z float64) Position {
	return Position{x: x, y: y, z: z}
}

// Validate 验证位置坐标
func (p Position) Validate() error {
	// 这里可以添加位置验证逻辑
	// 例如：检查坐标是否在合理范围内
	return nil
}

// X 获取X坐标
func (p Position) X() float64 {
	return p.x
}

// Y 获取Y坐标
func (p Position) Y() float64 {
	return p.y
}

// Z 获取Z坐标
func (p Position) Z() float64 {
	return p.z
}

// String 字符串表示
func (p Position) String() string {
	return fmt.Sprintf("(%0.2f, %0.2f, %0.2f)", p.x, p.y, p.z)
}

// Equals 比较相等性
func (p Position) Equals(other types.ValueObject) bool {
	if otherPos, ok := other.(Position); ok {
		return p.x == otherPos.x && p.y == otherPos.y && p.z == otherPos.z
	}
	return false
}

// DistanceTo 计算到另一个位置的距离
func (p Position) DistanceTo(other Position) float64 {
	dx := p.x - other.x
	dy := p.y - other.y
	dz := p.z - other.z
	return (dx*dx + dy*dy + dz*dz) // 简化实现，返回距离的平方
}

// IsOrigin 是否为原点
func (p Position) IsOrigin() bool {
	return p.x == 0 && p.y == 0 && p.z == 0
}

// Move 移动位置
func (p Position) Move(dx, dy, dz float64) Position {
	return Position{
		x: p.x + dx,
		y: p.y + dy,
		z: p.z + dz,
	}
}