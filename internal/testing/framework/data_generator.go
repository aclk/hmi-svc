package framework

import (
	"fmt"
	"math/rand"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/core"
	"go-backend/internal/domain/warehouse"
	"go-backend/internal/shared/types"
)

// DataGenerator 测试数据生成器
type DataGenerator struct {
	db     *gorm.DB
	rand   *rand.Rand
	now    time.Time
}

// NewDataGenerator 创建数据生成器
func NewDataGenerator(db *gorm.DB) *DataGenerator {
	return &DataGenerator{
		db:   db,
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
		now: time.Now(),
	}
}

// SetCurrentTime 设置当前时间（用于测试）
func (dg *DataGenerator) SetCurrentTime(t time.Time) {
	dg.now = t
}

// GenerateUser 生成用户数据
func (dg *DataGenerator) GenerateUser(overrides ...map[string]interface{}) *core.User {
	user := &core.User{
		ID:          dg.generateID(),
		Username:    dg.generateUsername(),
		Email:       dg.generateEmail(),
		Password:    "hashed_password_" + dg.randString(8),
		FirstName:   dg.generateFirstName(),
		LastName:    dg.generateLastName(),
		Role:        dg.generateRole(),
		IsActive:    true,
		CreatedAt:   dg.now,
		UpdatedAt:   dg.now,
		LastLoginAt: &dg.now,
	}

	// 应用覆盖参数
	if len(overrides) > 0 {
		dg.applyOverrides(user, overrides[0])
	}

	return user
}

// GenerateWarehouse 生成仓库数据
func (dg *DataGenerator) GenerateWarehouse(overrides ...map[string]interface{}) *warehouse.Warehouse {
	warehouse := &warehouse.Warehouse{
		ID:          dg.generateID(),
		Name:        dg.generateWarehouseName(),
		Code:        dg.generateCode("WH"),
		Address:     dg.generateAddress(),
		Description: dg.generateDescription(),
		IsActive:    true,
		CreatedAt:   dg.now,
		UpdatedAt:   dg.now,
	}

	// 应用覆盖参数
	if len(overrides) > 0 {
		dg.applyOverrides(warehouse, overrides[0])
	}

	return warehouse
}

// GenerateGrid 生成库位数据
func (dg *DataGenerator) GenerateGrid(warehouseID string, overrides ...map[string]interface{}) *warehouse.Grid {
	grid := &warehouse.Grid{
		ID:          dg.generateID(),
		WarehouseID: warehouseID,
		Code:        dg.generateCode("GRID"),
		Zone:        dg.generateZone(),
		Row:         dg.rand.Intn(100) + 1,
		Column:      dg.rand.Intn(100) + 1,
		Level:       dg.rand.Intn(10) + 1,
		Status:      dg.generateGridStatus(),
		Capacity:    dg.rand.Intn(1000) + 100,
		CreatedAt:   dg.now,
		UpdatedAt:   dg.now,
	}

	// 应用覆盖参数
	if len(overrides) > 0 {
		dg.applyOverrides(grid, overrides[0])
	}

	return grid
}

// GenerateInventory 生成库存数据
func (dg *DataGenerator) GenerateInventory(gridID string, overrides ...map[string]interface{}) *warehouse.Inventory {
	inventory := &warehouse.Inventory{
		ID:        dg.generateID(),
		GridID:    gridID,
		ItemCode:  dg.generateItemCode(),
		ItemName:  dg.generateItemName(),
		Quantity:  dg.rand.Intn(1000) + 1,
		Unit:      dg.generateUnit(),
		Status:    dg.generateInventoryStatus(),
		BatchCode: dg.generateBatchCode(),
		CreatedAt: dg.now,
		UpdatedAt: dg.now,
	}

	// 应用覆盖参数
	if len(overrides) > 0 {
		dg.applyOverrides(inventory, overrides[0])
	}

	return inventory
}

// GenerateUsers 批量生成用户
func (dg *DataGenerator) GenerateUsers(count int, overrides ...map[string]interface{}) []*core.User {
	users := make([]*core.User, count)
	for i := 0; i < count; i++ {
		var override map[string]interface{}
		if len(overrides) > 0 {
			override = overrides[0]
		}
		users[i] = dg.GenerateUser(override)
	}
	return users
}

// GenerateWarehouses 批量生成仓库
func (dg *DataGenerator) GenerateWarehouses(count int, overrides ...map[string]interface{}) []*warehouse.Warehouse {
	warehouses := make([]*warehouse.Warehouse, count)
	for i := 0; i < count; i++ {
		var override map[string]interface{}
		if len(overrides) > 0 {
			override = overrides[0]
		}
		warehouses[i] = dg.GenerateWarehouse(override)
	}
	return warehouses
}

// GenerateGrids 批量生成库位
func (dg *DataGenerator) GenerateGrids(warehouseID string, count int, overrides ...map[string]interface{}) []*warehouse.Grid {
	grids := make([]*warehouse.Grid, count)
	for i := 0; i < count; i++ {
		var override map[string]interface{}
		if len(overrides) > 0 {
			override = overrides[0]
		}
		grids[i] = dg.GenerateGrid(warehouseID, override)
	}
	return grids
}

// GenerateInventories 批量生成库存
func (dg *DataGenerator) GenerateInventories(gridID string, count int, overrides ...map[string]interface{}) []*warehouse.Inventory {
	inventories := make([]*warehouse.Inventory, count)
	for i := 0; i < count; i++ {
		var override map[string]interface{}
		if len(overrides) > 0 {
			override = overrides[0]
		}
		inventories[i] = dg.GenerateInventory(gridID, override)
	}
	return inventories
}

// CreateUsers 创建用户到数据库
func (dg *DataGenerator) CreateUsers(users []*core.User) error {
	for _, user := range users {
		if err := dg.db.Create(user).Error; err != nil {
			return fmt.Errorf("failed to create user %s: %w", user.Username, err)
		}
	}
	return nil
}

// CreateWarehouses 创建仓库到数据库
func (dg *DataGenerator) CreateWarehouses(warehouses []*warehouse.Warehouse) error {
	for _, wh := range warehouses {
		if err := dg.db.Create(wh).Error; err != nil {
			return fmt.Errorf("failed to create warehouse %s: %w", wh.Name, err)
		}
	}
	return nil
}

// CreateGrids 创建库位到数据库
func (dg *DataGenerator) CreateGrids(grids []*warehouse.Grid) error {
	for _, grid := range grids {
		if err := dg.db.Create(grid).Error; err != nil {
			return fmt.Errorf("failed to create grid %s: %w", grid.Code, err)
		}
	}
	return nil
}

// CreateInventories 创建库存到数据库
func (dg *DataGenerator) CreateInventories(inventories []*warehouse.Inventory) error {
	for _, inv := range inventories {
		if err := dg.db.Create(inv).Error; err != nil {
			return fmt.Errorf("failed to create inventory %s: %w", inv.ItemCode, err)
		}
	}
	return nil
}

// SeedBasicData 生成基础测试数据
func (dg *DataGenerator) SeedBasicData() error {
	// 生成仓库
	warehouses := dg.GenerateWarehouses(2)
	if err := dg.CreateWarehouses(warehouses); err != nil {
		return fmt.Errorf("failed to seed warehouses: %w", err)
	}

	// 生成库位
	for _, wh := range warehouses {
		grids := dg.GenerateGrids(wh.ID, 10)
		if err := dg.CreateGrids(grids); err != nil {
			return fmt.Errorf("failed to seed grids for warehouse %s: %w", wh.ID, err)
		}

		// 生成库存
		for _, grid := range grids {
			if dg.rand.Intn(2) == 1 { // 50%概率有库存
				inventories := dg.GenerateInventories(grid.ID, dg.rand.Intn(5)+1)
				if err := dg.CreateInventories(inventories); err != nil {
					return fmt.Errorf("failed to seed inventories for grid %s: %w", grid.ID, err)
				}
			}
		}
	}

	// 生成用户
	users := dg.GenerateUsers(5)
	if err := dg.CreateUsers(users); err != nil {
		return fmt.Errorf("failed to seed users: %w", err)
	}

	return nil
}

// 辅助方法

func (dg *DataGenerator) generateID() string {
	return fmt.Sprintf("test_%d_%s", dg.rand.Intn(1000000), dg.randString(8))
}

func (dg *DataGenerator) randString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[dg.rand.Intn(len(charset))]
	}
	return string(result)
}

func (dg *DataGenerator) generateUsername() string {
	prefixes := []string{"admin", "operator", "manager", "supervisor", "user"}
	return fmt.Sprintf("%s_%s", prefixes[dg.rand.Intn(len(prefixes))], dg.randString(6))
}

func (dg *DataGenerator) generateEmail() string {
	domains := []string{"test.com", "example.com", "demo.org", "sample.net"}
	return fmt.Sprintf("%s@%s", dg.randString(8), domains[dg.rand.Intn(len(domains))])
}

func (dg *DataGenerator) generateFirstName() string {
	names := []string{"张", "李", "王", "刘", "陈", "杨", "赵", "黄", "周", "吴"}
	return names[dg.rand.Intn(len(names))]
}

func (dg *DataGenerator) generateLastName() string {
	names := []string{"伟", "芳", "娜", "敏", "静", "丽", "强", "磊", "军", "洋"}
	return names[dg.rand.Intn(len(names))]
}

func (dg *DataGenerator) generateRole() string {
	roles := []string{"admin", "operator", "manager", "supervisor", "viewer"}
	return roles[dg.rand.Intn(len(roles))]
}

func (dg *DataGenerator) generateWarehouseName() string {
	names := []string{"主仓库", "分仓库A", "分仓库B", "临时仓库", "备用仓库"}
	return fmt.Sprintf("%s_%d", names[dg.rand.Intn(len(names))], dg.rand.Intn(100))
}

func (dg *DataGenerator) generateCode(prefix string) string {
	return fmt.Sprintf("%s_%d_%s", prefix, dg.rand.Intn(10000), dg.randString(4))
}

func (dg *DataGenerator) generateAddress() string {
	streets := []string{"工业大道", "科技路", "创业街", "发展路", "创新大道"}
	return fmt.Sprintf("%s%d号", streets[dg.rand.Intn(len(streets))], dg.rand.Intn(999)+1)
}

func (dg *DataGenerator) generateDescription() string {
	descriptions := []string{
		"主要存储区域",
		"临时存储区域",
		"高价值物品存储",
		"易碎品存储区域",
		"化学品存储区域",
	}
	return descriptions[dg.rand.Intn(len(descriptions))]
}

func (dg *DataGenerator) generateZone() string {
	zones := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	return zones[dg.rand.Intn(len(zones))]
}

func (dg *DataGenerator) generateGridStatus() string {
	statuses := []string{"empty", "occupied", "reserved", "maintenance", "blocked"}
	return statuses[dg.rand.Intn(len(statuses))]
}

func (dg *DataGenerator) generateItemCode() string {
	return fmt.Sprintf("ITEM_%s_%d", dg.randString(6), dg.rand.Intn(10000))
}

func (dg *DataGenerator) generateItemName() string {
	items := []string{"电子产品", "机械零件", "化工原料", "日用品", "食品", "服装"}
	return fmt.Sprintf("%s_%s", items[dg.rand.Intn(len(items))], dg.randString(4))
}

func (dg *DataGenerator) generateUnit() string {
	units := []string{"个", "件", "箱", "包", "套", "组", "千克", "克", "升", "毫升"}
	return units[dg.rand.Intn(len(units))]
}

func (dg *DataGenerator) generateInventoryStatus() string {
	statuses := []string{"normal", "damaged", "expired", "reserved", "quarantine"}
	return statuses[dg.rand.Intn(len(statuses))]
}

func (dg *DataGenerator) generateBatchCode() string {
	return fmt.Sprintf("BATCH_%s_%d", dg.randString(8), dg.rand.Intn(10000))
}

func (dg *DataGenerator) applyOverrides(obj interface{}, overrides map[string]interface{}) {
	// 使用反射或类型断言来应用覆盖参数
	// 这里简化实现，实际可以使用更复杂的反射逻辑
	switch v := obj.(type) {
	case *core.User:
		if id, ok := overrides["id"].(string); ok {
			v.ID = id
		}
		if username, ok := overrides["username"].(string); ok {
			v.Username = username
		}
		if email, ok := overrides["email"].(string); ok {
			v.Email = email
		}
		if role, ok := overrides["role"].(string); ok {
			v.Role = role
		}
		if isActive, ok := overrides["is_active"].(bool); ok {
			v.IsActive = isActive
		}
	case *warehouse.Warehouse:
		if id, ok := overrides["id"].(string); ok {
			v.ID = id
		}
		if name, ok := overrides["name"].(string); ok {
			v.Name = name
		}
		if code, ok := overrides["code"].(string); ok {
			v.Code = code
		}
		if isActive, ok := overrides["is_active"].(bool); ok {
			v.IsActive = isActive
		}
	case *warehouse.Grid:
		if id, ok := overrides["id"].(string); ok {
			v.ID = id
		}
		if code, ok := overrides["code"].(string); ok {
			v.Code = code
		}
		if warehouseID, ok := overrides["warehouse_id"].(string); ok {
			v.WarehouseID = warehouseID
		}
		if status, ok := overrides["status"].(string); ok {
			v.Status = status
		}
	case *warehouse.Inventory:
		if id, ok := overrides["id"].(string); ok {
			v.ID = id
		}
		if itemCode, ok := overrides["item_code"].(string); ok {
			v.ItemCode = itemCode
		}
		if gridID, ok := overrides["grid_id"].(string); ok {
			v.GridID = gridID
		}
		if quantity, ok := overrides["quantity"].(int); ok {
			v.Quantity = quantity
		}
		if status, ok := overrides["status"].(string); ok {
			v.Status = status
		}
	}
}

// TestDataSet 测试数据集
type TestDataSet struct {
	Users       []*core.User
	Warehouses  []*warehouse.Warehouse
	Grids       []*warehouse.Grid
	Inventories []*warehouse.Inventory
}

// GenerateDataSet 生成完整测试数据集
func (dg *DataGenerator) GenerateDataSet(userCount, warehouseCount, gridCountPerWarehouse, inventoryCountPerGrid int) *TestDataSet {
	dataSet := &TestDataSet{}

	// 生成用户
	dataSet.Users = dg.GenerateUsers(userCount)

	// 生成仓库
	dataSet.Warehouses = dg.GenerateWarehouses(warehouseCount)

	// 为每个仓库生成库位
	for _, wh := range dataSet.Warehouses {
		grids := dg.GenerateGrids(wh.ID, gridCountPerWarehouse)
		dataSet.Grids = append(dataSet.Grids, grids...)

		// 为每个库位生成库存
		for _, grid := range grids {
			if dg.rand.Intn(2) == 1 { // 50%概率有库存
				inventories := dg.GenerateInventories(grid.ID, inventoryCountPerGrid)
				dataSet.Inventories = append(dataSet.Inventories, inventories...)
			}
		}
	}

	return dataSet
}

// SaveDataSet 保存数据集到数据库
func (dg *DataGenerator) SaveDataSet(dataSet *TestDataSet) error {
	if err := dg.CreateUsers(dataSet.Users); err != nil {
		return err
	}
	if err := dg.CreateWarehouses(dataSet.Warehouses); err != nil {
		return err
	}
	if err := dg.CreateGrids(dataSet.Grids); err != nil {
		return err
	}
	if err := dg.CreateInventories(dataSet.Inventories); err != nil {
		return err
	}
	return nil
}