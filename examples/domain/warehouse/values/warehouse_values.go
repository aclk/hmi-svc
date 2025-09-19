package values

import (
	"fmt"
	"regexp"
	"strings"

	"go-backend/internal/shared/types"
)

// WarehouseID 仓库ID值对象
type WarehouseID struct {
	value string
}

// NewWarehouseID 创建仓库ID
func NewWarehouseID(value string) (WarehouseID, error) {
	id := WarehouseID{value: strings.TrimSpace(value)}
	if err := id.Validate(); err != nil {
		return WarehouseID{}, err
	}
	return id, nil
}

// MustWarehouseID 创建仓库ID（会panic）
func MustWarehouseID(value string) WarehouseID {
	id, err := NewWarehouseID(value)
	if err != nil {
		panic(err)
	}
	return id
}

// Validate 验证仓库ID
func (id WarehouseID) Validate() error {
	if id.value == "" {
		return fmt.Errorf("warehouse ID cannot be empty")
	}

	if len(id.value) < 2 || len(id.value) > 20 {
		return fmt.Errorf("warehouse ID must be between 2 and 20 characters")
	}

	// 验证格式：字母开头，可包含字母、数字、连字符
	matched, _ := regexp.MatchString(`^[A-Z][A-Z0-9-]*$`, id.value)
	if !matched {
		return fmt.Errorf("warehouse ID must start with uppercase letter and contain only uppercase letters, numbers, and hyphens")
	}

	return nil
}

// Value 获取值
func (id WarehouseID) Value() string {
	return id.value
}

// String 字符串表示
func (id WarehouseID) String() string {
	return id.value
}

// Equals 比较相等性
func (id WarehouseID) Equals(other types.ValueObject) bool {
	if otherID, ok := other.(WarehouseID); ok {
		return id.value == otherID.value
	}
	return false
}

// IsEmpty 检查是否为空
func (id WarehouseID) IsEmpty() bool {
	return id.value == ""
}

// GridCode 格位编码值对象
type GridCode struct {
	value string
}

// NewGridCode 创建格位编码
func NewGridCode(value string) (GridCode, error) {
	code := GridCode{value: strings.TrimSpace(strings.ToUpper(value))}
	if err := code.Validate(); err != nil {
		return GridCode{}, err
	}
	return code, nil
}

// MustGridCode 创建格位编码（会panic）
func MustGridCode(value string) GridCode {
	code, err := NewGridCode(value)
	if err != nil {
		panic(err)
	}
	return code
}

// Validate 验证格位编码
func (g GridCode) Validate() error {
	if g.value == "" {
		return fmt.Errorf("grid code cannot be empty")
	}

	if len(g.value) < 3 || len(g.value) > 20 {
		return fmt.Errorf("grid code must be between 3 and 20 characters")
	}

	// 验证格式：区域-行-列（如：A-01-001, B-10-050）
	matched, _ := regexp.MatchString(`^[A-Z]-\d{2,3}-\d{3}$`, g.value)
	if !matched {
		return fmt.Errorf("grid code must follow format: Area-Row-Column (e.g., A-01-001)")
	}

	return nil
}

// Value 获取值
func (g GridCode) Value() string {
	return g.value
}

// String 字符串表示
func (g GridCode) String() string {
	return g.value
}

// Equals 比较相等性
func (g GridCode) Equals(other types.ValueObject) bool {
	if otherCode, ok := other.(GridCode); ok {
		return g.value == otherCode.value
	}
	return false
}

// GetArea 获取区域
func (g GridCode) GetArea() string {
	parts := strings.Split(g.value, "-")
	if len(parts) >= 1 {
		return parts[0]
	}
	return ""
}

// GetRow 获取行号
func (g GridCode) GetRow() string {
	parts := strings.Split(g.value, "-")
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}

// GetColumn 获取列号
func (g GridCode) GetColumn() string {
	parts := strings.Split(g.value, "-")
	if len(parts) >= 3 {
		return parts[2]
	}
	return ""
}

// TrayCode 托盘编码值对象
type TrayCode struct {
	value string
}

// NewTrayCode 创建托盘编码
func NewTrayCode(value string) (TrayCode, error) {
	code := TrayCode{value: strings.TrimSpace(strings.ToUpper(value))}
	if err := code.Validate(); err != nil {
		return TrayCode{}, err
	}
	return code, nil
}

// MustTrayCode 创建托盘编码（会panic）
func MustTrayCode(value string) TrayCode {
	code, err := NewTrayCode(value)
	if err != nil {
		panic(err)
	}
	return code
}

// Validate 验证托盘编码
func (t TrayCode) Validate() error {
	if t.value == "" {
		return fmt.Errorf("tray code cannot be empty")
	}

	if len(t.value) < 4 || len(t.value) > 20 {
		return fmt.Errorf("tray code must be between 4 and 20 characters")
	}

	// 验证格式：T-年月日-序号（如：T-240101-001）
	matched, _ := regexp.MatchString(`^T-\d{6}-\d{3,6}$`, t.value)
	if !matched {
		return fmt.Errorf("tray code must follow format: T-YYMMDD-NNNNNN")
	}

	return nil
}

// Value 获取值
func (t TrayCode) Value() string {
	return t.value
}

// String 字符串表示
func (t TrayCode) String() string {
	return t.value
}

// Equals 比较相等性
func (t TrayCode) Equals(other types.ValueObject) bool {
	if otherCode, ok := other.(TrayCode); ok {
		return t.value == otherCode.value
	}
	return false
}

// GetDate 获取日期部分
func (t TrayCode) GetDate() string {
	parts := strings.Split(t.value, "-")
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}

// GetSequence 获取序号部分
func (t TrayCode) GetSequence() string {
	parts := strings.Split(t.value, "-")
	if len(parts) >= 3 {
		return parts[2]
	}
	return ""
}

// ItemCode 物品编码值对象
type ItemCode struct {
	value string
}

// NewItemCode 创建物品编码
func NewItemCode(value string) (ItemCode, error) {
	code := ItemCode{value: strings.TrimSpace(strings.ToUpper(value))}
	if err := code.Validate(); err != nil {
		return ItemCode{}, err
	}
	return code, nil
}

// Validate 验证物品编码
func (i ItemCode) Validate() error {
	if i.value == "" {
		return fmt.Errorf("item code cannot be empty")
	}

	if len(i.value) < 3 || len(i.value) > 50 {
		return fmt.Errorf("item code must be between 3 and 50 characters")
	}

	// 允许字母、数字、连字符、下划线
	matched, _ := regexp.MatchString(`^[A-Z0-9_-]+$`, i.value)
	if !matched {
		return fmt.Errorf("item code must contain only uppercase letters, numbers, hyphens, and underscores")
	}

	return nil
}

// Value 获取值
func (i ItemCode) Value() string {
	return i.value
}

// String 字符串表示
func (i ItemCode) String() string {
	return i.value
}

// Equals 比较相等性
func (i ItemCode) Equals(other types.ValueObject) bool {
	if otherCode, ok := other.(ItemCode); ok {
		return i.value == otherCode.value
	}
	return false
}

// Weight 重量值对象
type Weight struct {
	value float64
	unit  string
}

// NewWeight 创建重量
func NewWeight(value float64, unit string) (Weight, error) {
	weight := Weight{
		value: value,
		unit:  strings.ToLower(strings.TrimSpace(unit)),
	}
	if err := weight.Validate(); err != nil {
		return Weight{}, err
	}
	return weight, nil
}

// Validate 验证重量
func (w Weight) Validate() error {
	if w.value < 0 {
		return fmt.Errorf("weight cannot be negative")
	}

	if w.value > 1000000 { // 最大1000吨
		return fmt.Errorf("weight cannot exceed 1000000 kg")
	}

	validUnits := map[string]bool{
		"g":  true,  // 克
		"kg": true,  // 千克
		"t":  true,  // 吨
		"lb": true,  // 磅
		"oz": true,  // 盎司
	}

	if !validUnits[w.unit] {
		return fmt.Errorf("invalid weight unit: %s", w.unit)
	}

	return nil
}

// Value 获取值
func (w Weight) Value() float64 {
	return w.value
}

// Unit 获取单位
func (w Weight) Unit() string {
	return w.unit
}

// String 字符串表示
func (w Weight) String() string {
	return fmt.Sprintf("%.2f %s", w.value, w.unit)
}

// Equals 比较相等性
func (w Weight) Equals(other types.ValueObject) bool {
	if otherWeight, ok := other.(Weight); ok {
		return w.value == otherWeight.value && w.unit == otherWeight.unit
	}
	return false
}

// ConvertTo 转换单位
func (w Weight) ConvertTo(targetUnit string) (Weight, error) {
	targetUnit = strings.ToLower(strings.TrimSpace(targetUnit))

	// 先转换为克作为基准单位
	var grams float64
	switch w.unit {
	case "g":
		grams = w.value
	case "kg":
		grams = w.value * 1000
	case "t":
		grams = w.value * 1000000
	case "lb":
		grams = w.value * 453.592
	case "oz":
		grams = w.value * 28.3495
	default:
		return Weight{}, fmt.Errorf("unsupported source unit: %s", w.unit)
	}

	// 再转换为目标单位
	var targetValue float64
	switch targetUnit {
	case "g":
		targetValue = grams
	case "kg":
		targetValue = grams / 1000
	case "t":
		targetValue = grams / 1000000
	case "lb":
		targetValue = grams / 453.592
	case "oz":
		targetValue = grams / 28.3495
	default:
		return Weight{}, fmt.Errorf("unsupported target unit: %s", targetUnit)
	}

	return NewWeight(targetValue, targetUnit)
}

// Dimensions 尺寸值对象
type Dimensions struct {
	length float64
	width  float64
	height float64
	unit   string
}

// NewDimensions 创建尺寸
func NewDimensions(length, width, height float64, unit string) (Dimensions, error) {
	dimensions := Dimensions{
		length: length,
		width:  width,
		height: height,
		unit:   strings.ToLower(strings.TrimSpace(unit)),
	}
	if err := dimensions.Validate(); err != nil {
		return Dimensions{}, err
	}
	return dimensions, nil
}

// Validate 验证尺寸
func (d Dimensions) Validate() error {
	if d.length <= 0 || d.width <= 0 || d.height <= 0 {
		return fmt.Errorf("dimensions must be positive")
	}

	if d.length > 100 || d.width > 100 || d.height > 100 { // 最大100米
		return fmt.Errorf("dimensions cannot exceed 100 meters")
	}

	validUnits := map[string]bool{
		"mm": true, // 毫米
		"cm": true, // 厘米
		"m":  true, // 米
		"in": true, // 英寸
		"ft": true, // 英尺
	}

	if !validUnits[d.unit] {
		return fmt.Errorf("invalid dimension unit: %s", d.unit)
	}

	return nil
}

// Length 获取长度
func (d Dimensions) Length() float64 {
	return d.length
}

// Width 获取宽度
func (d Dimensions) Width() float64 {
	return d.width
}

// Height 获取高度
func (d Dimensions) Height() float64 {
	return d.height
}

// Unit 获取单位
func (d Dimensions) Unit() string {
	return d.unit
}

// String 字符串表示
func (d Dimensions) String() string {
	return fmt.Sprintf("%.2f×%.2f×%.2f %s", d.length, d.width, d.height, d.unit)
}

// Equals 比较相等性
func (d Dimensions) Equals(other types.ValueObject) bool {
	if otherDim, ok := other.(Dimensions); ok {
		return d.length == otherDim.length &&
			d.width == otherDim.width &&
			d.height == otherDim.height &&
			d.unit == otherDim.unit
	}
	return false
}

// Volume 计算体积
func (d Dimensions) Volume() float64 {
	return d.length * d.width * d.height
}

// GridStatus 格位状态值对象
type GridStatus struct {
	value string
}

const (
	GridStatusEmpty     = "empty"     // 空闲
	GridStatusOccupied  = "occupied"  // 占用
	GridStatusReserved  = "reserved"  // 预留
	GridStatusLocked    = "locked"    // 锁定
	GridStatusMaintenance = "maintenance" // 维护中
	GridStatusError     = "error"     // 故障
)

var validGridStatuses = map[string]bool{
	GridStatusEmpty:       true,
	GridStatusOccupied:    true,
	GridStatusReserved:    true,
	GridStatusLocked:      true,
	GridStatusMaintenance: true,
	GridStatusError:       true,
}

// NewGridStatus 创建格位状态
func NewGridStatus(value string) (GridStatus, error) {
	status := GridStatus{value: strings.TrimSpace(strings.ToLower(value))}
	if err := status.Validate(); err != nil {
		return GridStatus{}, err
	}
	return status, nil
}

// Validate 验证格位状态
func (s GridStatus) Validate() error {
	if s.value == "" {
		return fmt.Errorf("grid status cannot be empty")
	}
	if !validGridStatuses[s.value] {
		return fmt.Errorf("invalid grid status: %s", s.value)
	}
	return nil
}

// Value 获取值
func (s GridStatus) Value() string {
	return s.value
}

// String 字符串表示
func (s GridStatus) String() string {
	return s.value
}

// Equals 比较相等性
func (s GridStatus) Equals(other types.ValueObject) bool {
	if otherStatus, ok := other.(GridStatus); ok {
		return s.value == otherStatus.value
	}
	return false
}

// IsEmpty 是否为空
func (s GridStatus) IsEmpty() bool {
	return s.value == GridStatusEmpty
}

// IsOccupied 是否被占用
func (s GridStatus) IsOccupied() bool {
	return s.value == GridStatusOccupied
}

// IsReserved 是否被预留
func (s GridStatus) IsReserved() bool {
	return s.value == GridStatusReserved
}

// IsLocked 是否被锁定
func (s GridStatus) IsLocked() bool {
	return s.value == GridStatusLocked
}

// IsInMaintenance 是否在维护中
func (s GridStatus) IsInMaintenance() bool {
	return s.value == GridStatusMaintenance
}

// IsError 是否有错误
func (s GridStatus) IsError() bool {
	return s.value == GridStatusError
}

// CanStore 是否可以存储
func (s GridStatus) CanStore() bool {
	return s.IsEmpty()
}

// CanRetrieve 是否可以取出
func (s GridStatus) CanRetrieve() bool {
	return s.IsOccupied()
}