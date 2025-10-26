//go:build e2e
// +build e2e

package scenarios_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"go-backend/tests/e2e/framework"
)

// WarehouseOperationsTestSuite 仓库操作E2E测试套件
type WarehouseOperationsTestSuite struct {
	framework.E2ETestSuite

	// 页面对象
	loginPage        framework.LoginPage
	dashboardPage    framework.DashboardPage
	machinePage      framework.MachinePage
	inventoryPage    framework.InventoryPage
	orderPage        framework.OrderPage
	reportingPage    framework.ReportingPage

	// 测试数据
	testUser         *TestDataUser
	testMachine      *TestDataMachine
	testInventory    *TestDataInventory
	testOrder        *TestDataOrder
}

// TestDataUser 测试用户数据
type TestDataUser struct {
	Username    string
	Password    string
	FirstName   string
	LastName    string
	Role        string
}

// TestDataMachine 测试机器数据
type TestDataMachine struct {
	ID          string
	Name        string
	Type        string
	Code        string
	Location    string
	Status      string
}

// TestDataInventory 测试库存数据
type TestDataInventory struct {
	SKU         string
	Name        string
	Category    string
	Quantity    int
	Location    string
}

// TestDataOrder 测试订单数据
type TestDataOrder struct {
	ID          string
	Type        string
	Priority    string
	CustomerID  string
	Items       []OrderItem
}

// OrderItem 订单项
type OrderItem struct {
	SKU      string
	Quantity int
	Location string
}

// SetupSuite 设置测试套件
func (suite *WarehouseOperationsTestSuite) SetupSuite() {
	suite.E2ETestSuite.SetupSuite()

	// 初始化页面对象
	suite.initializePages()

	// 准备测试数据
	suite.prepareTestData()
}

// initializePages 初始化页面对象
func (suite *WarehouseOperationsTestSuite) initializePages() {
	suite.loginPage = suite.GetPage("login").(framework.LoginPage)
	suite.dashboardPage = suite.GetPage("dashboard").(framework.DashboardPage)
	suite.machinePage = suite.GetPage("machine").(framework.MachinePage)
	suite.inventoryPage = suite.GetPage("inventory").(framework.InventoryPage)
	suite.orderPage = suite.GetPage("order").(framework.OrderPage)
	suite.reportingPage = suite.GetPage("reporting").(framework.ReportingPage)
}

// prepareTestData 准备测试数据
func (suite *WarehouseOperationsTestSuite) prepareTestData() {
	// 准备测试用户
	suite.testUser = &TestDataUser{
		Username:  "test_operator",
		Password:  "SecurePass123!",
		FirstName: "Test",
		LastName:  "Operator",
		Role:      "operator",
	}

	// 准备测试机器
	suite.testMachine = &TestDataMachine{
		ID:       "VLM-E2E-001",
		Name:     "E2E Test VLM",
		Type:     "VerticalLiftModule",
		Code:     "VLME2E001",
		Location: "Warehouse A - Zone 1",
		Status:   "online",
	}

	// 准备测试库存
	suite.testInventory = &TestDataInventory{
		SKU:      "E2E-TEST-001",
		Name:     "E2E Test Product",
		Category: "Electronics",
		Quantity: 100,
		Location: "A1-B2-C3",
	}

	// 准备测试订单
	suite.testOrder = &TestDataOrder{
		ID:         "E2E-ORDER-001",
		Type:       "outbound",
		Priority:   "normal",
		CustomerID: "E2E-CUST-001",
		Items: []OrderItem{
			{
				SKU:      "E2E-TEST-001",
				Quantity: 5,
				Location: "A1-B2-C3",
			},
		},
	}

	// 保存测试数据到框架中
	suite.SetTestData("testUser", suite.testUser)
	suite.SetTestData("testMachine", suite.testMachine)
	suite.SetTestData("testInventory", suite.testInventory)
	suite.SetTestData("testOrder", suite.testOrder)
}

// TestLoginFlow 测试登录流程
func (suite *WarehouseOperationsTestSuite) TestLoginFlow() {
	browser := suite.CreateBrowser()
	defer browser.Close()

	// 1. 访问登录页面
	err := suite.loginPage.Navigate(browser)
	require.NoError(suite.T(), err)

	// 验证登录页面加载
	suite.AssertPageTitle(browser, "VLM HMI - Login")
	suite.AssertElementVisible(browser, "#username")
	suite.AssertElementVisible(browser, "#password")
	suite.AssertElementVisible(browser, "#login-button")

	// 2. 输入无效凭据
	suite.InputText(browser, "#username", "invalid")
	suite.InputText(browser, "#password", "invalid")
	suite.ClickElement(browser, "#login-button")

	// 验证错误消息显示
	suite.AssertElementVisible(browser, ".error-message")
	suite.AssertElementContains(browser, ".error-message", "Invalid credentials")

	// 3. 输入有效凭据
	suite.InputText(browser, "#username", suite.testUser.Username)
	suite.InputText(browser, "#password", suite.testUser.Password)
	suite.ClickElement(browser, "#login-button")

	// 验证登录成功，跳转到仪表板
	suite.WaitForElement(browser, ".dashboard-container", 10*time.Second)
	suite.AssertPageURL(browser, suite.E2EFramework.ServerURL+"/dashboard")
	suite.AssertPageTitle(browser, "VLM HMI - Dashboard")

	// 验证用户信息显示
	suite.AssertElementContains(browser, ".user-info", suite.testUser.FirstName)
	suite.AssertElementContains(browser, ".user-info", suite.testUser.LastName)
}

// TestMachineStatusMonitoring 测试机器状态监控
func (suite *WarehouseOperationsTestSuite) TestMachineStatusMonitoring() {
	browser := suite.CreateBrowser()
	defer browser.Close()

	// 1. 登录系统
	suite.loginAndNavigateTo(browser, "/dashboard")

	// 2. 导航到机器监控页面
	suite.dashboardPage.NavigateToMachineMonitoring(browser)
	suite.WaitForElement(browser, ".machine-list", 10*time.Second)

	// 3. 验证机器列表显示
	suite.AssertElementVisible(browser, ".machine-list")
	suite.AssertElementContains(browser, ".machine-list", suite.testMachine.Name)
	suite.AssertElementContains(browser, ".machine-list", suite.testMachine.Code)

	// 4. 点击机器详情
	suite.ClickElement(browser, fmt.Sprintf("[data-machine-id='%s']", suite.testMachine.ID))
	suite.WaitForElement(browser, ".machine-details", 5*time.Second)

	// 5. 验证机器详情信息
	suite.AssertElementContains(browser, ".machine-details", suite.testMachine.Name)
	suite.AssertElementContains(browser, ".machine-details", suite.testMachine.Type)
	suite.AssertElementContains(browser, ".machine-details", suite.testMachine.Location)
	suite.AssertElementContains(browser, ".machine-status", suite.testMachine.Status)

	// 6. 验证实时状态更新
	initialStatus := suite.getElementText(browser, ".machine-status")
	suite.E2EFramework.Wait(2 * time.Second) // 等待状态更新
	updatedStatus := suite.getElementText(browser, ".machine-status")

	// 状态应该保持一致或者有合理的更新
	assert.True(suite.T(),
		initialStatus == updatedStatus || isValidStatusTransition(initialStatus, updatedStatus),
		"Status should be consistent or have valid transition")

	// 7. 验证健康指标显示
	suite.AssertElementVisible(browser, ".health-metrics")
	suite.AssertElementVisible(browser, ".cpu-usage")
	suite.AssertElementVisible(browser, ".memory-usage")
	suite.AssertElementVisible(browser, ".temperature")

	// 8. 测试机器控制
	if suite.testMachine.Status == "online" {
		suite.ClickElement(browser, ".control-button[data-action='maintenance']")
		suite.WaitForElement(browser, ".confirmation-dialog", 3*time.Second)
		suite.ClickElement(browser, ".confirm-button")
		suite.WaitForElementToDisappear(browser, ".confirmation-dialog", 3*time.Second)

		// 验证状态更新
		suite.E2EFramework.Wait(2 * time.Second)
		newStatus := suite.getElementText(browser, ".machine-status")
		assert.Equal(suite.T(), "maintenance", newStatus)
	}
}

// TestInventoryManagement 测试库存管理
func (suite *WarehouseOperationsTestSuite) TestInventoryManagement() {
	browser := suite.CreateBrowser()
	defer browser.Close()

	// 1. 登录系统
	suite.loginAndNavigateTo(browser, "/dashboard")

	// 2. 导航到库存管理页面
	suite.dashboardPage.NavigateToInventory(browser)
	suite.WaitForElement(browser, ".inventory-list", 10*time.Second)

	// 3. 搜索库存项
	suite.InputText(browser, "#search-input", suite.testInventory.SKU)
	suite.ClickElement(browser, "#search-button")
	suite.E2EFramework.Wait(1 * time.Second)

	// 4. 验证搜索结果
	suite.AssertElementVisible(browser, ".inventory-item")
	suite.AssertElementContains(browser, ".inventory-item", suite.testInventory.SKU)
	suite.AssertElementContains(browser, ".inventory-item", suite.testInventory.Name)

	// 5. 查看库存详情
	suite.ClickElement(browser, fmt.Sprintf("[data-sku='%s']", suite.testInventory.SKU))
	suite.WaitForElement(browser, ".inventory-details", 5*time.Second)

	// 6. 验证库存详情
	suite.AssertElementContains(browser, ".inventory-details", suite.testInventory.SKU)
	suite.AssertElementContains(browser, ".inventory-details", suite.testInventory.Name)
	suite.AssertElementContains(browser, ".inventory-details", fmt.Sprintf("%d", suite.testInventory.Quantity))
	suite.AssertElementContains(browser, ".inventory-details", suite.testInventory.Location)

	// 7. 测试库存调整
	suite.ClickElement(browser, ".adjust-inventory-button")
	suite.WaitForElement(browser, ".adjustment-dialog", 3*time.Second)

	// 输入调整数量
	suite.InputText(browser, "#adjustment-quantity", "10")
	suite.SelectOption(browser, "#adjustment-type", "increase")
	suite.ClickElement(browser, "#adjustment-reason", "Manual adjustment for testing")

	// 提交调整
	suite.ClickElement(browser, "#submit-adjustment")
	suite.WaitForElementToDisappear(browser, ".adjustment-dialog", 3*time.Second)

	// 8. 验证库存更新
	suite.E2EFramework.Wait(2 * time.Second)
	updatedQuantity := suite.getElementText(browser, ".current-quantity")
	assert.Equal(suite.T(), "110", updatedQuantity) // 100 + 10

	// 9. 验证库存历史记录
	suite.ClickElement(browser, ".view-history-button")
	suite.WaitForElement(browser, ".inventory-history", 5*time.Second)
	suite.AssertElementVisible(browser, ".history-item")
	suite.AssertElementContains(browser, ".history-item", "Manual adjustment for testing")
}

// TestOrderProcessing 测试订单处理
func (suite *WarehouseOperationsTestSuite) TestOrderProcessing() {
	browser := suite.CreateBrowser()
	defer browser.Close()

	// 1. 登录系统
	suite.loginAndNavigateTo(browser, "/dashboard")

	// 2. 导航到订单管理页面
	suite.dashboardPage.NavigateToOrders(browser)
	suite.WaitForElement(browser, ".order-list", 10*time.Second)

	// 3. 创建新订单
	suite.ClickElement(browser, "#create-order-button")
	suite.WaitForElement(browser, ".order-form", 5*time.Second)

	// 填写订单信息
	suite.InputText(browser, "#order-customer", suite.testOrder.CustomerID)
	suite.SelectOption(browser, "#order-type", suite.testOrder.Type)
	suite.SelectOption(browser, "#order-priority", suite.testOrder.Priority)

	// 添加订单项
	suite.ClickElement(browser, "#add-item-button")
	suite.WaitForElement(browser, ".item-form", 3*time.Second)

	suite.InputText(browser, "#item-sku", suite.testOrder.Items[0].SKU)
	suite.InputText(browser, "#item-quantity", fmt.Sprintf("%d", suite.testOrder.Items[0].Quantity))
	suite.InputText(browser, "#item-location", suite.testOrder.Items[0].Location)

	suite.ClickElement(browser, "#save-item-button")
	suite.WaitForElementToDisappear(browser, ".item-form", 3*time.Second)

	// 提交订单
	suite.ClickElement(browser, "#submit-order")
	suite.WaitForElementToDisappear(browser, ".order-form", 5*time.Second)

	// 4. 验证订单创建成功
	suite.E2EFramework.Wait(2 * time.Second)
	suite.AssertElementVisible(browser, ".order-item")
	suite.AssertElementContains(browser, ".order-item", suite.testOrder.CustomerID)

	// 5. 处理订单
	suite.ClickElement(browser, ".process-order-button")
	suite.WaitForElement(browser, ".order-processing", 5*time.Second)

	// 6. 验证处理步骤
	suite.AssertElementVisible(browser, ".processing-steps")
	suite.AssertElementVisible(browser, ".step[data-step='picking']")
	suite.AssertElementVisible(browser, ".step[data-step='packing']")
	suite.AssertElementVisible(browser, ".step[data-step='shipping']")

	// 7. 模拟拣货完成
	suite.ClickElement(browser, ".complete-step[data-step='picking']")
	suite.E2EFramework.Wait(1 * time.Second)

	// 验证步骤状态更新
	suite.AssertElementContains(browser, ".step[data-step='picking']", "completed")

	// 8. 模拟打包完成
	suite.ClickElement(browser, ".complete-step[data-step='packing']")
	suite.E2EFramework.Wait(1 * time.Second)

	// 9. 完成订单
	suite.ClickElement(browser, "#complete-order")
	suite.WaitForElement(browser, ".order-completed", 5*time.Second)

	// 10. 验证订单完成
	suite.AssertElementContains(browser, ".order-completed", "Order completed successfully")
	suite.AssertElementVisible(browser, ".order-summary")
}

// TestReportingWorkflow 测试报表工作流
func (suite *WarehouseOperationsTestSuite) TestReportingWorkflow() {
	browser := suite.CreateBrowser()
	defer browser.Close()

	// 1. 登录系统
	suite.loginAndNavigateTo(browser, "/dashboard")

	// 2. 导航到报表页面
	suite.dashboardPage.NavigateToReporting(browser)
	suite.WaitForElement(browser, ".reporting-dashboard", 10*time.Second)

	// 3. 生成机器性能报表
	suite.ClickElement(browser, "#machine-performance-report")
	suite.WaitForElement(browser, ".report-options", 5*time.Second)

	// 设置报表参数
	suite.SelectOption(browser, "#report-period", "last-7-days")
	suite.ClickElement(browser, "#include-all-machines")
	suite.ClickElement(browser, "#generate-report-button")

	// 4. 等待报表生成
	suite.WaitForElement(browser, ".report-results", 15*time.Second)
	suite.AssertElementVisible(browser, ".report-chart")
	suite.AssertElementVisible(browser, ".report-summary")

	// 5. 验证报表内容
	suite.AssertElementVisible(browser, ".machine-uptime")
	suite.AssertElementVisible(browser, ".error-rate")
	suite.AssertElementVisible(browser, ".throughput")

	// 6. 导出报表
	suite.ClickElement(browser, "#export-report-button")
	suite.WaitForElement(browser, ".export-options", 3*time.Second)

	suite.ClickElement(browser, "#export-pdf")
	suite.E2EFramework.Wait(3 * time.Second) // 等待导出完成

	// 7. 生成库存报表
	suite.ClickElement(browser, "#inventory-report")
	suite.WaitForElement(browser, ".report-options", 5*time.Second)

	suite.SelectOption(browser, "#inventory-report-type", "current-stock")
	suite.ClickElement(browser, "#generate-report-button")

	// 8. 验证库存报表
	suite.WaitForElement(browser, ".report-results", 10*time.Second)
	suite.AssertElementVisible(browser, ".inventory-table")
	suite.AssertElementContains(browser, ".inventory-table", suite.testInventory.SKU)

	// 9. 测试报表筛选
	suite.InputText(browser, "#report-filter", suite.testInventory.SKU)
	suite.ClickElement(browser, "#apply-filter")
	suite.E2EFramework.Wait(1 * time.Second)

	// 验证筛选结果
	suite.AssertElementVisible(browser, ".filtered-results")
	suite.AssertElementContains(browser, ".filtered-results", suite.testInventory.Name)
}

// TestRealTimeUpdates 测试实时更新
func (suite *WarehouseOperationsTestSuite) TestRealTimeUpdates() {
	browser := suite.CreateBrowser()
	defer browser.Close()

	// 1. 登录系统
	suite.loginAndNavigateTo(browser, "/dashboard")

	// 2. 打开实时监控页面
	suite.dashboardPage.NavigateToRealTimeMonitoring(browser)
	suite.WaitForElement(browser, ".real-time-dashboard", 10*time.Second)

	// 3. 验证WebSocket连接状态
	suite.AssertElementVisible(browser, ".connection-status")
	suite.AssertElementContains(browser, ".connection-status", "Connected")

	// 4. 观察实时数据更新
	initialMachineStatus := suite.getElementText(browser, ".machine-status[data-machine-id='"+suite.testMachine.ID+"']")

	// 模拟外部状态变化（通过API调用）
	suite.simulateMachineStatusChange(suite.testMachine.ID, "busy")

	// 验证状态实时更新
	updated := suite.E2EFramework.WaitUntil(func() bool {
		currentStatus := suite.getElementText(browser, ".machine-status[data-machine-id='"+suite.testMachine.ID+"']")
		return currentStatus != initialMachineStatus
	}, 10*time.Second)

	assert.True(suite.T(), updated, "Machine status should update in real-time")

	// 5. 测试库存实时更新
	initialInventory = suite.getElementText(browser, ".inventory-quantity[data-sku='"+suite.testInventory.SKU+"']")

	// 模拟库存变化
	suite.simulateInventoryChange(suite.testInventory.SKU, 95)

	// 验证库存更新
	updated = suite.E2EFramework.WaitUntil(func() bool {
		currentQuantity := suite.getElementText(browser, ".inventory-quantity[data-sku='"+suite.testInventory.SKU+"']")
		return currentQuantity != initialInventory
	}, 10*time.Second)

	assert.True(suite.T(), updated, "Inventory quantity should update in real-time")

	// 6. 测试通知系统
	suite.AssertElementVisible(browser, ".notification-panel")
	suite.AssertElementVisible(browser, ".notification-item")
	suite.AssertElementContains(browser, ".notification-item", "status change")
}

// TestCrossBrowserCompatibility 测试跨浏览器兼容性
func (suite *WarehouseOperationsTestSuite) TestCrossBrowserCompatibility() {
	// 这个测试需要在不同浏览器中运行
	// 在实际实现中，可能需要配置测试矩阵

	browsers := []string{"chrome", "firefox"}

	for _, browserType := range browsers {
		suite.Run(fmt.Sprintf("Browser_%s", browserType), func() {
			// 为每个浏览器类型创建专门的浏览器实例
			browser := suite.CreateBrowser()
			defer browser.Close()

			// 执行基本功能测试
			suite.performBasicWorkflowTest(browser)
		})
	}
}

// performBasicWorkflowTest 执行基本工作流测试
func (suite *WarehouseOperationsTestSuite) performBasicWorkflowTest(browser *framework.BrowserInstance) {
	// 登录
	suite.loginAndNavigateTo(browser, "/dashboard")

	// 验证仪表板
	suite.AssertElementVisible(browser, ".dashboard-container")

	// 导航到机器页面
	suite.dashboardPage.NavigateToMachineMonitoring(browser)
	suite.WaitForElement(browser, ".machine-list", 10*time.Second)

	// 验证机器列表
	suite.AssertElementVisible(browser, ".machine-list")

	// 导航到库存页面
	suite.dashboardPage.NavigateToInventory(browser)
	suite.WaitForElement(browser, ".inventory-list", 10*time.Second)

	// 验证库存列表
	suite.AssertElementVisible(browser, ".inventory-list")
}

// 辅助方法

// loginAndNavigateTo 登录并导航到指定页面
func (suite *WarehouseOperationsTestSuite) loginAndNavigateTo(browser *framework.BrowserInstance, path string) {
	// 导航到登录页面
	err := suite.loginPage.Navigate(browser)
	require.NoError(suite.T(), err)

	// 执行登录
	err = suite.loginPage.Login(browser, suite.testUser.Username, suite.testUser.Password)
	require.NoError(suite.T(), err)

	// 等待页面加载
	suite.WaitForElement(browser, ".main-content", 10*time.Second)

	// 如果指定了路径，导航到该页面
	if path != "/dashboard" {
		suite.NavigateTo(browser, path)
	}
}

// NavigateTo 导航到指定路径
func (suite *WarehouseOperationsTestSuite) NavigateTo(browser *framework.BrowserInstance, path string) {
	url := suite.E2EFramework.ServerURL + path
	err := chromedp.Run(browser.Context,
		chromedp.Navigate(url),
	)
	require.NoError(suite.T(), err)
}

// getElementText 获取元素文本
func (suite *WarehouseOperationsTestSuite) getElementText(browser *framework.BrowserInstance, selector string) string {
	var text string
	err := chromedp.Run(browser.Context,
		chromedp.Text(selector, &text, chromedp.NodeVisible, chromedp.ByQuery),
	)
	if err != nil {
		suite.T().Logf("Failed to get text for selector %s: %v", selector, err)
		return ""
	}
	return text
}

// SelectOption 选择下拉选项
func (suite *WarehouseOperationsTestSuite) SelectOption(browser *framework.BrowserInstance, selector, value string) {
	js := fmt.Sprintf(`
		document.querySelector('%s').value = '%s';
		document.querySelector('%s').dispatchEvent(new Event('change'));
	`, selector, value, selector)

	err := chromedp.Run(browser.Context,
		chromedp.Evaluate(js, nil),
	)
	require.NoError(suite.T(), err)
}

// simulateMachineStatusChange 模拟机器状态变化
func (suite *WarehouseOperationsTestSuite) simulateMachineStatusChange(machineID, status string) {
	// 通过API调用模拟状态变化
	// 在实际实现中，这里应该调用相应的API端点
	suite.HTTPClient().Put(fmt.Sprintf("/api/machines/%s/status", machineID), map[string]interface{}{
		"status": status,
	})
}

// simulateInventoryChange 模拟库存变化
func (suite *WarehouseOperationsTestSuite) simulateInventoryChange(sku string, quantity int) {
	// 通过API调用模拟库存变化
	suite.HTTPClient().Put(fmt.Sprintf("/api/inventory/%s", sku), map[string]interface{}{
		"quantity": quantity,
	})
}

// isValidStatusTransition 验证状态转换是否有效
func isValidStatusTransition(from, to string) bool {
	validTransitions := map[string][]string{
		"offline":  {"online", "maintenance"},
		"online":   {"busy", "maintenance", "offline"},
		"busy":     {"online", "maintenance", "offline"},
		"maintenance": {"online", "offline"},
	}

	if transitions, exists := validTransitions[from]; exists {
		for _, valid := range transitions {
			if valid == to {
				return true
			}
		}
	}
	return false
}

// TestWarehouseOperationsTestSuite 运行测试套件
func TestWarehouseOperationsTestSuite(t *testing.T) {
	suite.Run(t, new(WarehouseOperationsTestSuite))
}