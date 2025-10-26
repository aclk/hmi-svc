package framework

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/logging"
	"go-backend/internal/testing/framework"
)

// E2ETestFramework E2E测试框架
type E2ETestFramework struct {
	// 基础组件
	TestFramework *framework.TestFramework

	// E2E特定组件
	HTTPClient    *E2EHTTPClient
	BrowserPool   *BrowserPool
	PageFactory   *PageFactory
	DataManager   *E2EDataManager

	// 配置
	Config        *E2EConfig

	// 测试环境
	ServerURL     string
	WebURL        string
	WebSocketURL  string

	// 测试状态
	TestContext   context.Context
	TestData      map[string]interface{}
}

// E2EConfig E2E测试配置
type E2EConfig struct {
	// 服务器配置
	ServerPort       int
	ServerHost       string
	UseExternalServer bool
	ExternalServerURL string

	// 浏览器配置
	BrowserType      string // "chrome", "firefox", "safari"
	Headless         bool
	BrowserTimeout   time.Duration
	ViewportWidth    int
	ViewportHeight   int

	// 测试数据配置
	UseRealData      bool
	DataSeedPath     string
	CleanupAfterTest bool

	// 性能配置
	EnableMetrics    bool
	EnableTracing    bool
	ScreenshotOnFail bool
}

// DefaultE2EConfig 默认E2E配置
func DefaultE2EConfig() *E2EConfig {
	return &E2EConfig{
		ServerPort:       8080,
		ServerHost:       "localhost",
		UseExternalServer: false,
		BrowserType:      "chrome",
		Headless:         strings.ToLower(os.Getenv("CI")) == "true", // CI环境使用headless模式
		BrowserTimeout:   30 * time.Second,
		ViewportWidth:    1920,
		ViewportHeight:   1080,
		UseRealData:      false,
		DataSeedPath:     "tests/e2e/fixtures/data",
		CleanupAfterTest: true,
		EnableMetrics:    true,
		EnableTracing:    false,
		ScreenshotOnFail: true,
	}
}

// NewE2ETestFramework 创建E2E测试框架
func NewE2ETestFramework(t *testing.T, opts *E2EConfig) *E2ETestFramework {
	if opts == nil {
		opts = DefaultE2EConfig()
	}

	framework := &E2ETestFramework{
		Config:      opts,
		TestContext: context.Background(),
		TestData:    make(map[string]interface{}),
	}

	// 初始化基础测试框架
	if err := framework.initializeBaseFramework(t); err != nil {
		t.Fatalf("Failed to initialize base framework: %v", err)
	}

	// 初始化E2E组件
	if err := framework.initializeE2EComponents(t); err != nil {
		t.Fatalf("Failed to initialize E2E components: %v", err)
	}

	return framework
}

// initializeBaseFramework 初始化基础测试框架
func (ef *E2ETestFramework) initializeBaseFramework(t *testing.T) error {
	testOptions := &framework.TestOptions{
		UseInMemoryDB:    false,
		AutoMigrate:      true,
		LoadFixtures:     ef.Config.UseRealData,
		FixtureSets:      []string{"e2e_basic"},
		EnableWebSocket:  true,
		EnablePLCMock:    true,
		AutoCleanup:      ef.Config.CleanupAfterTest,
	}

	ef.TestFramework = framework.NewTestFramework(t, testOptions)

	// 设置服务器URL
	if ef.Config.UseExternalServer {
		ef.ServerURL = ef.Config.ExternalServerURL
	} else {
		ef.ServerURL = fmt.Sprintf("http://%s:%d", ef.Config.ServerHost, ef.Config.ServerPort)
	}

	ef.WebSocketURL = strings.Replace(ef.ServerURL, "http://", "ws://", 1) + "/ws"

	return nil
}

// initializeE2EComponents 初始化E2E组件
func (ef *E2ETestFramework) initializeE2EComponents(t *testing.T) error {
	var err error

	// 创建HTTP客户端
	ef.HTTPClient = NewE2EHTTPClient(ef.ServerURL, ef.TestFramework.Logger)

	// 创建浏览器池
	ef.BrowserPool, err = NewBrowserPool(&BrowserPoolConfig{
		BrowserType:    ef.Config.BrowserType,
		Headless:       ef.Config.Headless,
		Timeout:        ef.Config.BrowserTimeout,
		MaxConcurrent:  5,
		ViewportWidth:  ef.Config.ViewportWidth,
		ViewportHeight: ef.Config.ViewportHeight,
	})
	if err != nil {
		return fmt.Errorf("failed to create browser pool: %w", err)
	}

	// 创建页面工厂
	ef.PageFactory = NewPageFactory(ef.BrowserPool, ef.ServerURL)

	// 创建数据管理器
	ef.DataManager = NewE2EDataManager(ef.TestFramework.DB, ef.Config.DataSeedPath)

	return nil
}

// Setup 设置测试环境
func (ef *E2ETestFramework) Setup(t *testing.T) error {
	// 如果使用外部服务器，跳过服务器启动
	if !ef.Config.UseExternalServer {
		// 启动测试服务器
		if err := ef.startTestServer(); err != nil {
			return fmt.Errorf("failed to start test server: %w", err)
		}
	}

	// 准备测试数据
	if err := ef.prepareTestData(t); err != nil {
		return fmt.Errorf("failed to prepare test data: %w", err)
	}

	// 等待服务器就绪
	if err := ef.waitForServer(); err != nil {
		return fmt.Errorf("server not ready: %w", err)
	}

	return nil
}

// startTestServer 启动测试服务器
func (ef *E2ETestFramework) startTestServer() error {
	// 这里应该启动真实的Go服务器
	// 在实际实现中，这需要调用main.go中的服务器启动逻辑
	// 暂时返回nil，假设服务器已经启动
	return nil
}

// prepareTestData 准备测试数据
func (ef *E2ETestFramework) prepareTestData(t *testing.T) error {
	if ef.Config.UseRealData {
		// 从文件加载测试数据
		if err := ef.DataManager.LoadFromFile(ef.Config.DataSeedPath); err != nil {
			t.Logf("Warning: Failed to load test data from file: %v", err)
		}
	} else {
		// 生成测试数据
		if err := ef.DataManager.GenerateTestData(); err != nil {
			return fmt.Errorf("failed to generate test data: %w", err)
		}
	}

	return nil
}

// waitForServer 等待服务器就绪
func (ef *E2ETestFramework) waitForServer() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for server to be ready")
		default:
			resp, err := ef.HTTPClient.Get("/health")
			if err == nil && resp.StatusCode == http.StatusOK {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// Cleanup 清理测试环境
func (ef *E2ETestFramework) Cleanup(t *testing.T) {
	// 清理测试数据
	if ef.Config.CleanupAfterTest && ef.DataManager != nil {
		ef.DataManager.Cleanup()
	}

	// 关闭浏览器池
	if ef.BrowserPool != nil {
		ef.BrowserPool.Close()
	}

	// 清理基础框架
	if ef.TestFramework != nil {
		ef.TestFramework.Cleanup(t)
	}
}

// TakeScreenshot 截图
func (ef *E2ETestFramework) TakeScreenshot(t *testing.T, browser *BrowserInstance, filename string) {
	if browser == nil {
		return
	}

	// 创建截图目录
	screenshotDir := "tests/e2e/screenshots"
	os.MkdirAll(screenshotDir, 0755)

	// 生成完整文件名
	timestamp := time.Now().Format("20060102_150405")
	fullFilename := fmt.Sprintf("%s_%s_%s.png", t.Name(), filename, timestamp)
	fullPath := filepath.Join(screenshotDir, fullFilename)

	// 截图
	var screenshot []byte
	if err := chromedp.Run(browser.Context,
		chromedp.FullScreenshot(&screenshot, 90),
	); err != nil {
		t.Logf("Failed to take screenshot: %v", err)
		return
	}

	// 保存截图
	if err := os.WriteFile(fullPath, screenshot, 0644); err != nil {
		t.Logf("Failed to save screenshot: %v", err)
		return
	}

	t.Logf("Screenshot saved: %s", fullPath)
}

// CreateBrowser 创建浏览器实例
func (ef *E2ETestFramework) CreateBrowser(t *testing.T) *BrowserInstance {
	browser, err := ef.BrowserPool.GetBrowser()
	if err != nil {
		t.Fatalf("Failed to create browser: %v", err)
	}

	// 设置测试失败时自动截图
	if ef.Config.ScreenshotOnFail {
		t.Cleanup(func() {
			if t.Failed() {
				ef.TakeScreenshot(t, browser, "failure")
			}
		})
	}

	// 设置测试结束时关闭浏览器
	t.Cleanup(func() {
		ef.BrowserPool.ReturnBrowser(browser)
	})

	return browser
}

// GetPage 获取页面对象
func (ef *E2ETestFramework) GetPage(t *testing.T, pageType string) Page {
	browser := ef.CreateBrowser(t)
	return ef.PageFactory.CreatePage(pageType, browser)
}

// SetTestData 设置测试数据
func (ef *E2ETestFramework) SetTestData(key string, value interface{}) {
	ef.TestData[key] = value
}

// GetTestData 获取测试数据
func (ef *E2ETestFramework) GetTestData(key string) (interface{}, bool) {
	value, exists := ef.TestData[key]
	return value, exists
}

// Wait 等待指定时间
func (ef *E2ETestFramework) Wait(duration time.Duration) {
	time.Sleep(duration)
}

// WaitUntil 等待条件满足
func (ef *E2ETestFramework) WaitUntil(condition func() bool, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			if condition() {
				return true
			}
		}
	}
}

// E2ETestSuite E2E测试套件基类
type E2ETestSuite struct {
	suite.Suite
	E2EFramework *E2ETestFramework
}

// SetupSuite 设置测试套件
func (s *E2ETestSuite) SetupSuite() {
	s.E2EFramework = NewE2ETestFramework(s.T(), DefaultE2EConfig())
}

// TearDownSuite 清理测试套件
func (s *E2ETestSuite) TearDownSuite() {
	if s.E2EFramework != nil {
		s.E2EFramework.Cleanup(s.T())
	}
}

// SetupTest 设置每个测试
func (s *E2ETestSuite) SetupTest() {
	if err := s.E2EFramework.Setup(s.T()); err != nil {
		s.FailNow("Failed to setup test", err)
	}
}

// TearDownTest 清理每个测试
func (s *E2ETestSuite) TearDownTest() {
	// 这里可以添加每个测试后的清理逻辑
}

// GetPage 获取页面
func (s *E2ETestSuite) GetPage(pageType string) Page {
	return s.E2EFramework.GetPage(s.T(), pageType)
}

// CreateBrowser 创建浏览器实例
func (s *E2ETestSuite) CreateBrowser() *BrowserInstance {
	return s.E2EFramework.CreateBrowser(s.T())
}

// HTTPClient 获取HTTP客户端
func (s *E2ETestSuite) HTTPClient() *E2EHTTPClient {
	return s.E2EFramework.HTTPClient
}

// SetTestData 设置测试数据
func (s *E2ETestSuite) SetTestData(key string, value interface{}) {
	s.E2EFramework.SetTestData(key, value)
}

// GetTestData 获取测试数据
func (s *E2ETestSuite) GetTestData(key string) (interface{}, bool) {
	return s.E2EFramework.GetTestData(key)
}

// AssertPageTitle 断言页面标题
func (s *E2ETestSuite) AssertPageTitle(browser *BrowserInstance, expectedTitle string) {
	var title string
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Title(&title),
	))
	assert.Equal(s.T(), expectedTitle, title)
}

// AssertPageURL 断言页面URL
func (s *E2ETestSuite) AssertPageURL(browser *BrowserInstance, expectedURL string) {
	var url string
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Location(&url),
	))
	assert.Equal(s.T(), expectedURL, url)
}

// AssertElementVisible 断言元素可见
func (s *E2ETestSuite) AssertElementVisible(browser *BrowserInstance, selector string) {
	var visible bool
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Visible(selector, &visible),
	))
	assert.True(s.T(), visible, "Element should be visible: %s", selector)
}

// AssertElementNotVisible 断言元素不可见
func (s *E2ETestSuite) AssertElementNotVisible(browser *BrowserInstance, selector string) {
	var visible bool
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Visible(selector, &visible),
	))
	assert.False(s.T(), visible, "Element should not be visible: %s", selector)
}

// AssertElementText 断言元素文本
func (s *E2ETestSuite) AssertElementText(browser *BrowserInstance, selector, expectedText string) {
	var text string
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Text(selector, &text, chromedp.NodeVisible, chromedp.ByQuery),
	))
	assert.Equal(s.T(), expectedText, text)
}

// AssertElementContains 断言元素包含文本
func (s *E2ETestSuite) AssertElementContains(browser *BrowserInstance, selector, expectedText string) {
	var text string
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Text(selector, &text, chromedp.NodeVisible, chromedp.ByQuery),
	))
	assert.Contains(s.T(), text, expectedText)
}

// ClickElement 点击元素
func (s *E2ETestSuite) ClickElement(browser *BrowserInstance, selector string) {
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.Click(selector, chromedp.NodeVisible, chromedp.ByQuery),
	))
}

// InputText 输入文本
func (s *E2ETestSuite) InputText(browser *BrowserInstance, selector, text string) {
	require.NoError(s.T(), chromedp.Run(browser.Context,
		chromedp.SendKeys(selector, text, chromedp.NodeVisible, chromedp.ByQuery),
	))
}

// WaitForElement 等待元素出现
func (s *E2ETestSuite) WaitForElement(browser *BrowserInstance, selector string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(browser.Context, timeout)
	defer cancel()

	err := chromedp.Run(ctx,
		chromedp.WaitVisible(selector, chromedp.ByQuery),
	)
	return err == nil
}

// WaitForElementToDisappear 等待元素消失
func (s *E2ETestSuite) WaitForElementToDisappear(browser *BrowserInstance, selector string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(browser.Context, timeout)
	defer cancel()

	err := chromedp.Run(ctx,
		chromedp.WaitNotPresent(selector, chromedp.ByQuery),
	)
	return err == nil
}