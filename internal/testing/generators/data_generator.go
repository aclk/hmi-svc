package generators

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"go-backend/internal/domain/device/entity"
	"go-backend/internal/domain/inventory/entity"
	"go-backend/internal/domain/order/entity"
	"go-backend/internal/domain/auth/entity"
	"go-backend/internal/shared/types"
)

// DataGenerator 测试数据生成器
type DataGenerator struct {
	rand          *rand.Rand
	seed          int64
	customizers   map[string]interface{}
	locales       []string
	categories    []string
	manufacturers []string
}

// NewDataGenerator 创建数据生成器
func NewDataGenerator(seed int64) *DataGenerator {
	return &DataGenerator{
		rand:    rand.New(rand.NewSource(seed)),
		seed:    seed,
		locales: []string{"en_US", "zh_CN", "ja_JP"},
		categories: []string{
			"Electronics", "Mechanical", "Electrical", "Pneumatic",
			"Hydraulic", "Sensors", "Actuators", "Controllers",
		},
		manufacturers: []string{
			"Siemens", "Rockwell", "Schneider", "Mitsubishi",
			"Omron", "Beckhoff", "Bosch", "Fanuc", "Yaskawa",
		},
		customizers: make(map[string]interface{}),
	}
}

// SetCustomizer 设置自定义生成器
func (dg *DataGenerator) SetCustomizer(name string, customizer interface{}) {
	dg.customizers[name] = customizer
}

// GenerateMachine 生成机器数据
func (dg *DataGenerator) GenerateMachine() *entity.Machine {
	names := []string{"VLM", "AGV", "Robot", "Conveyor", "Sorter", "Picker"}
	types := []string{"VerticalLiftModule", "AutomatedGuidedVehicle", "ArticulatedRobot",
		"BeltConveyor", "WheelSorter", "OrderPicker"}

	locations := []string{"Warehouse-A", "Warehouse-B", "Production-Line-1", "Production-Line-2"}

	name := fmt.Sprintf("%s-%03d",
		dg.randChoice(names),
		dg.rand.Intn(999)+1)

	machineType := dg.randChoice(types)
	code := dg.GenerateCode(strings.ToUpper(machineType))

	description := fmt.Sprintf("Automated %s for material handling",
		strings.ToLower(strings.ReplaceAll(machineType, "-", " ")))

	location := fmt.Sprintf("%s-Zone-%d",
		dg.randChoice(locations),
		dg.rand.Intn(10)+1)

	createInput := entity.CreateMachineInput{
		Name:        name,
		Type:        machineType,
		Code:        code,
		Description: description,
		Location:    location,
	}

	machine, err := entity.NewMachine(createInput)
	if err != nil {
		// 如果创建失败，返回一个基本的结构
		return &entity.Machine{
			Name:        name,
			Type:        machineType,
			Code:        code,
			Description: description,
			Location:    location,
		}
	}

	// 添加随机属性
	dg.addMachineProperties(machine)

	return machine
}

// addMachineProperties 添加机器属性
func (dg *DataGenerator) addMachineProperties(machine *entity.Machine) {
	properties := map[string]interface{}{
		"manufacturer":    dg.randChoice(dg.manufacturers),
		"model":          fmt.Sprintf("X-%d", dg.rand.Intn(9999)+1000),
		"serial_number":  dg.GenerateSerialNumber(),
		"install_date":   dg.randDate(time.Now().AddDate(-5, 0, 0), time.Now()),
		"capacity":       dg.rand.Intn(1000) + 100,
		"height":         float64(dg.rand.Intn(2000)+1000) / 100, // 10.00 - 30.00
		"width":          float64(dg.rand.Intn(1500)+500) / 100,  // 5.00 - 20.00
		"depth":          float64(dg.rand.Intn(2000)+1000) / 100, // 10.00 - 30.00
		"weight":         dg.rand.Intn(5000) + 1000,             // 1000 - 6000 kg
		"voltage":        dg.randChoice([]int{220, 380, 480}),
		"power_consumption": dg.rand.Intn(5000) + 1000,         // 1000 - 6000 W
		"operating_temp": fmt.Sprintf("%.1f°C", float64(dg.rand.Intn(400)+100)/10), // 10.0 - 50.0°C
	}

	for key, value := range properties {
		machine.SetProperty(key, value)
	}
}

// GenerateInventoryItem 生成库存项
func (dg *DataGenerator) GenerateInventoryItem() *entity.InventoryItem {
	prefixes := []string{"ELEC", "MECH", "SENS", "ACT", "CTRL"}
	categories := []string{"Resistor", "Capacitor", "Sensor", "Motor", "Controller", "Cable", "Valve"}

	category := dg.randChoice(categories)
	sku := fmt.Sprintf("%s-%03d-%06d",
		dg.randChoice(prefixes),
		dg.rand.Intn(999)+1,
		dg.rand.Intn(999999)+1)

	name := fmt.Sprintf("%s %s", category, dg.GenerateWord())

	description := fmt.Sprintf("Industrial %s for automation systems",
		strings.ToLower(category))

	unit := dg.randChoice([]string{"Piece", "Box", "Roll", "Meter", "Set", "Pair"})

	quantity := dg.rand.Intn(1000) + 10
	minQuantity := dg.rand.Intn(quantity/2) + 1
	maxQuantity := quantity + dg.rand.Intn(1000) + 100

	location := fmt.Sprintf("%c%1d-%c%1d-%c%1d",
		'A'+dg.rand.Intn(10), dg.rand.Intn(5)+1,
		'A'+dg.rand.Intn(10), dg.rand.Intn(5)+1,
		'A'+dg.rand.Intn(10), dg.rand.Intn(5)+1)

	createInput := entity.CreateInventoryItemInput{
		SKU:         sku,
		Name:        name,
		Description: description,
		Category:    dg.randChoice(dg.categories),
		Unit:        unit,
		Quantity:    quantity,
		MinQuantity: minQuantity,
		MaxQuantity: maxQuantity,
		Location:    location,
	}

	item, err := entity.NewInventoryItem(createInput)
	if err != nil {
		return &entity.InventoryItem{
			SKU:         sku,
			Name:        name,
			Description: description,
			Category:    dg.randChoice(dg.categories),
			Unit:        unit,
			Quantity:    quantity,
			MinQuantity: minQuantity,
			MaxQuantity: maxQuantity,
			Location:    location,
		}
	}

	// 添加额外属性
	dg.addInventoryProperties(item)

	return item
}

// addInventoryProperties 添加库存属性
func (dg *DataGenerator) addInventoryProperties(item *entity.InventoryItem) {
	properties := map[string]interface{}{
		"weight_kg":      float64(dg.rand.Intn(1000)) / 100,           // 0.00 - 10.00 kg
		"dimensions_cm":  fmt.Sprintf("%.1fx%.1fx%.1f",
			float64(dg.rand.Intn(500)+100)/10, // length
			float64(dg.rand.Intn(300)+50)/10,  // width
			float64(dg.rand.Intn(400)+50)/10), // height
		"shelf_life":     dg.randChoice([]int{30, 60, 90, 180, 365}), // days
		"storage_temp":   fmt.Sprintf("%d°C", dg.rand.Intn(40)-10),   // -10 to 30°C
		"hazard_class":   dg.randChoice([]string{"None", "Flammable", "Corrosive", "Toxic"}),
		"supplier":       fmt.Sprintf("Supplier-%03d", dg.rand.Intn(999)+1),
		"cost_per_unit":  float64(dg.rand.Intn(10000)+100) / 100,    // $1.00 - $101.00
		"reorder_point":  item.MinQuantity,
		"lead_time_days": dg.rand.Intn(30) + 1,                       // 1-30 days
	}

	for key, value := range properties {
		item.SetProperty(key, value)
	}
}

// GenerateOrder 生成订单
func (dg *DataGenerator) GenerateOrder(itemCount int) *entity.Order {
	customerIDs := []string{"CUST-001", "CUST-002", "CUST-003", "CUST-004", "CUST-005"}
	orderTypes := []entity.OrderType{entity.OrderTypeInbound, entity.OrderTypeOutbound, entity.OrderTypeTransfer}
	priorities := []entity.OrderPriority{entity.OrderPriorityLow, entity.OrderPriorityNormal, entity.OrderPriorityHigh, entity.OrderPriorityUrgent}

	customerID := dg.randChoice(customerIDs)
	orderType := dg.randChoice(orderTypes)
	priority := dg.randChoice(priorities)

	// 生成订单项
	items := make([]entity.OrderItemInput, itemCount)
	for i := 0; i < itemCount; i++ {
		items[i] = entity.OrderItemInput{
			SKU:      dg.GenerateSKU(),
			Quantity: dg.rand.Intn(100) + 1,
			Location: dg.GenerateLocation(),
		}
	}

	createInput := entity.CreateOrderInput{
		CustomerID: customerID,
		Type:       orderType,
		Priority:   priority,
		Items:      items,
	}

	order, err := entity.NewOrder(createInput)
	if err != nil {
		return &entity.Order{
			CustomerID: customerID,
			Type:       orderType,
			Priority:   priority,
			Items:      dg.convertOrderItems(items),
		}
	}

	return order
}

// convertOrderItems 转换订单项
func (dg *DataGenerator) convertOrderItems(inputs []entity.OrderItemInput) []entity.OrderItem {
	items := make([]entity.OrderItem, len(inputs))
	for i, input := range inputs {
		items[i] = entity.OrderItem{
			SKU:      input.SKU,
			Quantity: input.Quantity,
			Location: input.Location,
		}
	}
	return items
}

// GenerateUser 生成用户
func (dg *DataGenerator) GenerateUser(role string) *entity.User {
	firstNames := []string{"张", "李", "王", "刘", "陈", "杨", "赵", "黄", "周", "吴"}
	lastNames := []string{"伟", "芳", "娜", "秀英", "敏", "静", "丽", "强", "磊", "军"}

	if role == "" {
		roles := []string{"admin", "operator", "supervisor", "maintainer", "viewer"}
		role = dg.randChoice(roles)
	}

	firstName := dg.randChoice(firstNames)
	lastName := dg.randChoice(lastNames)

	username := fmt.Sprintf("%s%s_%d",
		strings.ToLower(lastName),
		strings.ToLower(firstName),
		dg.rand.Intn(9999)+1)

	email := fmt.Sprintf("%s.%s@company.com",
		strings.ToLower(lastName),
		strings.ToLower(firstName))

	createInput := entity.CreateUserInput{
		Username:  username,
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Role:      role,
		Password:  "SecurePass123!", // 默认密码
	}

	user, err := entity.NewUser(createInput)
	if err != nil {
		return &entity.User{
			Username:  username,
			Email:     email,
			FirstName: firstName,
			LastName:  lastName,
			Role:      role,
		}
	}

	return user
}

// GeneratePLCTag 生成PLC标签
func (dg *DataGenerator) GeneratePLCTag() entity.PLCTag {
	tagTypes := []string{"uint16", "int16", "uint32", "int32", "float", "bool"}
	prefixes := []string{"Status", "Position", "Speed", "Temperature", "Pressure", "Flow", "Level", "Voltage", "Current"}

	tagType := dg.randChoice(tagTypes)
	prefix := dg.randChoice(prefixes)
	name := fmt.Sprintf("%s_%s", prefix, strings.ToLower(dg.GenerateWord()))
	address := uint16(dg.rand.Intn(10000))

	var value interface{}
	switch tagType {
	case "uint16":
		value = uint16(dg.rand.Intn(65536))
	case "int16":
		value = int16(dg.rand.Intn(32768) - 16384)
	case "uint32":
		value = uint32(dg.rand.Int63())
	case "int32":
		value = int32(dg.rand.Int63() - 2147483648)
	case "float":
		value = float64(dg.rand.Intn(10000)) / 100
	case "bool":
		value = dg.rand.Intn(2) == 1
	}

	return entity.PLCTag{
		Name:      name,
		Address:   address,
		Type:      tagType,
		Value:     value,
		Quality:   "Good",
		Timestamp: time.Now(),
	}
}

// 便捷方法

// randChoice 从切片中随机选择一个元素
func (dg *DataGenerator) randChoice[T any](slice []T) T {
	return slice[dg.rand.Intn(len(slice))]
}

// GenerateCode 生成代码
func (dg *DataGenerator) GenerateCode(prefix string) string {
	return fmt.Sprintf("%s-%d-%06d",
		prefix,
		time.Now().Year(),
		dg.rand.Intn(999999)+1)
}

// GenerateSKU 生成SKU
func (dg *DataGenerator) GenerateSKU() string {
	prefixes := []string{"ELEC", "MECH", "SENS", "ACT", "CTRL", "CABL", "VALV", "MOTR"}
	return fmt.Sprintf("%s-%03d-%06d",
		dg.randChoice(prefixes),
		dg.rand.Intn(999)+1,
		dg.rand.Intn(999999)+1)
}

// GenerateSerialNumber 生成序列号
func (dg *DataGenerator) GenerateSerialNumber() string {
	return fmt.Sprintf("SN%02d%02d%06d-%04d",
		time.Now().Year()%100,
		int(time.Now().Month()),
		dg.rand.Intn(999999)+1,
		dg.rand.Intn(9999)+1)
}

// GenerateLocation 生成位置
func (dg *DataGenerator) GenerateLocation() string {
	return fmt.Sprintf("%c%1d-%c%1d-%c%1d",
		'A'+dg.rand.Intn(20), dg.rand.Intn(9)+1,
		'A'+dg.rand.Intn(20), dg.rand.Intn(9)+1,
		'A'+dg.rand.Intn(20), dg.rand.Intn(9)+1)
}

// GenerateWord 生成随机单词
func (dg *DataGenerator) GenerateWord() string {
	words := []string{
		"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta",
		"Omega", "Sigma", "Tau", "Phi", "Chi", "Psi", "Lambda", "Kappa",
		"Prime", "Ultra", "Max", "Pro", "Elite", "Plus", "Advanced", "Smart",
		"Digital", "Auto", "Fast", "Quick", "Rapid", "Swift", "Speed",
		"Power", "Force", "Strong", "Mighty", "Heavy", "Light", "Mini",
	}
	return dg.randChoice(words)
}

// randDate 生成随机日期
func (dg *DataGenerator) randDate(start, end time.Time) time.Time {
	delta := end.Sub(start)
	sec := dg.rand.Int63n(int64(delta))
	return start.Add(time.Duration(sec))
}

// BatchGenerate 批量生成数据
func (dg *DataGenerator) BatchGenerate(dataType string, count int) []interface{} {
	switch dataType {
	case "machine":
		machines := make([]interface{}, count)
		for i := 0; i < count; i++ {
			machines[i] = dg.GenerateMachine()
		}
		return machines
	case "inventory":
		items := make([]interface{}, count)
		for i := 0; i < count; i++ {
			items[i] = dg.GenerateInventoryItem()
		}
		return items
	case "user":
		users := make([]interface{}, count)
		for i := 0; i < count; i++ {
			users[i] = dg.GenerateUser("")
		}
		return users
	case "plc_tag":
		tags := make([]interface{}, count)
		for i := 0; i < count; i++ {
			tags[i] = dg.GeneratePLCTag()
		}
		return tags
	default:
		return make([]interface{}, 0)
	}
}

// GenerateTestData 生成完整的测试数据集
func (dg *DataGenerator) GenerateTestData() *TestData {
	return &TestData{
		Machines:      dg.GenerateMachines(10),
		Inventory:     dg.GenerateInventoryItems(100),
		Users:         dg.GenerateUsers(20),
		Orders:        dg.GenerateOrders(50),
		PLCTags:       dg.GeneratePLCTags(200),
		GeneratedAt:   time.Now(),
		Seed:          dg.seed,
	}
}

// TestData 测试数据集
type TestData struct {
	Machines    []*entity.Machine
	Inventory   []*entity.InventoryItem
	Users       []*entity.User
	Orders      []*entity.Order
	PLCTags     []entity.PLCTag
	GeneratedAt time.Time
	Seed        int64
}

// GenerateMachines 生成多个机器
func (dg *DataGenerator) GenerateMachines(count int) []*entity.Machine {
	machines := make([]*entity.Machine, count)
	for i := 0; i < count; i++ {
		machines[i] = dg.GenerateMachine()
	}
	return machines
}

// GenerateInventoryItems 生成多个库存项
func (dg *DataGenerator) GenerateInventoryItems(count int) []*entity.InventoryItem {
	items := make([]*entity.InventoryItem, count)
	for i := 0; i < count; i++ {
		items[i] = dg.GenerateInventoryItem()
	}
	return items
}

// GenerateUsers 生成多个用户
func (dg *DataGenerator) GenerateUsers(count int) []*entity.User {
	users := make([]*entity.User, count)
	roles := []string{"admin", "operator", "supervisor", "maintainer", "viewer"}
	for i := 0; i < count; i++ {
		role := roles[i%len(roles)]
		users[i] = dg.GenerateUser(role)
	}
	return users
}

// GenerateOrders 生成多个订单
func (dg *DataGenerator) GenerateOrders(count int) []*entity.Order {
	orders := make([]*entity.Order, count)
	for i := 0; i < count; i++ {
		itemCount := dg.rand.Intn(10) + 1 // 1-10 items per order
		orders[i] = dg.GenerateOrder(itemCount)
	}
	return orders
}

// GeneratePLCTags 生成多个PLC标签
func (dg *DataGenerator) GeneratePLCTags(count int) []entity.PLCTag {
	tags := make([]entity.PLCTag, count)
	for i := 0; i < count; i++ {
		tags[i] = dg.GeneratePLCTag()
	}
	return tags
}