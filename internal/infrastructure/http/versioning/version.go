package versioning

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// VersionConfig 版本配置
type VersionConfig struct {
	DefaultVersion     string
	SupportedVersions  []string
	DeprecatedVersions map[string]DeprecationInfo
	HeaderName         string
	QueryParam         string
	URLPrefix          bool
	StrictVersioning   bool
	MinVersion         string
	MaxVersion         string
}

// DefaultVersionConfig 默认版本配置
func DefaultVersionConfig() VersionConfig {
	return VersionConfig{
		DefaultVersion:    "v1",
		SupportedVersions: []string{"v1", "v2"},
		DeprecatedVersions: map[string]DeprecationInfo{
			"v1": {
				DeprecatedAt:   time.Now().AddDate(0, -6, 0), // 6个月前弃用
				SunsetAt:       time.Now().AddDate(1, 0, 0),  // 1年后下线
				ReplacementVersion: "v2",
				WarningMessage: "API v1 is deprecated. Please migrate to v2. See migration guide at /docs/migration/v1-to-v2",
			},
		},
		HeaderName:       "API-Version",
		QueryParam:       "version",
		URLPrefix:        true,
		StrictVersioning: true,
		MinVersion:       "v1",
		MaxVersion:       "v2",
	}
}

// DeprecationInfo 弃用信息
type DeprecationInfo struct {
	DeprecatedAt       time.Time `json:"deprecated_at"`
	SunsetAt           time.Time `json:"sunset_at"`
	ReplacementVersion string    `json:"replacement_version"`
	WarningMessage     string    `json:"warning_message"`
	MigrationGuide     string    `json:"migration_guide"`
}

// VersionInfo 版本信息
type VersionInfo struct {
	Version            string          `json:"version"`
	Status             string          `json:"status"` // stable, deprecated, sunset
	DeprecationInfo    *DeprecationInfo `json:"deprecation_info,omitempty"`
	ReleaseDate        time.Time       `json:"release_date"`
	ChangelogURL       string          `json:"changelog_url"`
	DocumentationURL   string          `json:"documentation_url"`
	Features           []string        `json:"features"`
	BreakingChanges    []string        `json:"breaking_changes,omitempty"`
}

// APIVersionManager API版本管理器
type APIVersionManager struct {
	config   VersionConfig
	versions map[string]*VersionInfo
	routes   map[string]map[string][]RouteVersion // version -> path -> method -> RouteVersion
}

// RouteVersion 路由版本
type RouteVersion struct {
	Version     string
	Handler     gin.HandlerFunc
	Deprecated  bool
	Removed     bool
	Changes     []string
	Notes       string
}

// NewAPIVersionManager 创建API版本管理器
func NewAPIVersionManager(config VersionConfig) *APIVersionManager {
	manager := &APIVersionManager{
		config:   config,
		versions: make(map[string]*VersionInfo),
		routes:   make(map[string]map[string][]RouteVersion),
	}

	// 初始化版本信息
	manager.initVersions()

	return manager
}

// initVersions 初始化版本信息
func (m *APIVersionManager) initVersions() {
	m.versions["v1"] = &VersionInfo{
		Version:          "v1",
		Status:           "deprecated",
		ReleaseDate:      time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		ChangelogURL:     "/docs/changelog/v1",
		DocumentationURL: "/docs/api/v1",
		Features: []string{
			"Basic CRUD operations",
			"Authentication with JWT",
			"Machine control",
			"Warehouse management",
		},
	}

	m.versions["v2"] = &VersionInfo{
		Version:          "v2",
		Status:           "stable",
		ReleaseDate:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ChangelogURL:     "/docs/changelog/v2",
		DocumentationURL: "/docs/api/v2",
		Features: []string{
			"Enhanced CRUD operations with validation",
			"Improved authentication and authorization",
			"Advanced machine control with monitoring",
			"Comprehensive warehouse management",
			"Real-time notifications",
			"Advanced analytics",
		},
		BreakingChanges: []string{
			"Response format changed to include metadata",
			"Error codes standardized",
			"Some endpoint paths renamed for consistency",
		},
	}

	// 设置弃用信息
	if deprecationInfo, exists := m.config.DeprecatedVersions["v1"]; exists {
		m.versions["v1"].DeprecationInfo = &deprecationInfo
	}
}

// VersionDetection 版本检测中间件
func (m *APIVersionManager) VersionDetection() gin.HandlerFunc {
	return func(c *gin.Context) {
		version := m.detectVersion(c)

		// 验证版本
		if !m.isVersionSupported(version) {
			if m.config.StrictVersioning {
				response.BadRequest(c, "Unsupported API version",
					fmt.Sprintf("Supported versions: %s", strings.Join(m.config.SupportedVersions, ", ")))
				c.Abort()
				return
			} else {
				version = m.config.DefaultVersion
			}
		}

		// 检查版本状态
		if err := m.checkVersionStatus(c, version); err != nil {
			c.Abort()
			return
		}

		// 设置版本信息到上下文
		c.Set("api_version", version)
		c.Header("API-Version", version)

		// 添加弃用警告
		m.addDeprecationWarning(c, version)

		c.Next()
	}
}

// detectVersion 检测版本
func (m *APIVersionManager) detectVersion(c *gin.Context) string {
	// 1. 从URL路径检测
	if m.config.URLPrefix {
		path := c.Request.URL.Path
		if match := regexp.MustCompile(`/(v\d+)/`).FindStringSubmatch(path); len(match) > 1 {
			return match[1]
		}
	}

	// 2. 从请求头检测
	if version := c.GetHeader(m.config.HeaderName); version != "" {
		return version
	}

	// 3. 从查询参数检测
	if version := c.Query(m.config.QueryParam); version != "" {
		return version
	}

	// 4. 从Accept头检测
	if version := m.extractVersionFromAccept(c.GetHeader("Accept")); version != "" {
		return version
	}

	return m.config.DefaultVersion
}

// extractVersionFromAccept 从Accept头提取版本
func (m *APIVersionManager) extractVersionFromAccept(accept string) string {
	// 支持 application/vnd.api+json;version=v2 格式
	if strings.Contains(accept, "version=") {
		parts := strings.Split(accept, "version=")
		if len(parts) > 1 {
			version := strings.Split(parts[1], ";")[0]
			version = strings.TrimSpace(version)
			return version
		}
	}
	return ""
}

// isVersionSupported 检查版本是否支持
func (m *APIVersionManager) isVersionSupported(version string) bool {
	for _, supported := range m.config.SupportedVersions {
		if version == supported {
			return true
		}
	}
	return false
}

// checkVersionStatus 检查版本状态
func (m *APIVersionManager) checkVersionStatus(c *gin.Context, version string) error {
	versionInfo, exists := m.versions[version]
	if !exists {
		return nil
	}

	// 检查是否已下线
	if versionInfo.Status == "sunset" {
		response.NewBuilder(c).
			Error().
			Code(response.StatusGone).
			Message("API version no longer supported").
			AddError("VERSION_SUNSET", fmt.Sprintf("Version %s has been sunset. Please upgrade to %s",
				version, m.getLatestVersion())).
			JSON(response.StatusGone)
		return fmt.Errorf("version sunset")
	}

	// 检查是否接近下线时间
	if versionInfo.DeprecationInfo != nil {
		if time.Now().After(versionInfo.DeprecationInfo.SunsetAt) {
			versionInfo.Status = "sunset"
			response.NewBuilder(c).
				Error().
				Code(response.StatusGone).
				Message("API version no longer supported").
				AddError("VERSION_SUNSET", versionInfo.DeprecationInfo.WarningMessage).
				JSON(response.StatusGone)
			return fmt.Errorf("version sunset")
		}
	}

	return nil
}

// addDeprecationWarning 添加弃用警告
func (m *APIVersionManager) addDeprecationWarning(c *gin.Context, version string) {
	versionInfo, exists := m.versions[version]
	if !exists || versionInfo.Status != "deprecated" {
		return
	}

	if versionInfo.DeprecationInfo != nil {
		c.Header("Warning", fmt.Sprintf(`299 - "Deprecated API version. %s"`,
			versionInfo.DeprecationInfo.WarningMessage))
		c.Header("Sunset", versionInfo.DeprecationInfo.SunsetAt.Format(http.TimeFormat))
		c.Header("Link", fmt.Sprintf("<%s>; rel=\"successor-version\"",
			versionInfo.DeprecationInfo.ReplacementVersion))
	}
}

// VersionedRoute 版本化路由
func (m *APIVersionManager) VersionedRoute(path, method string, handlers map[string]gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.GetString("api_version")
		if version == "" {
			version = m.config.DefaultVersion
		}

		// 查找对应版本的处理器
		if handler, exists := handlers[version]; exists {
			handler(c)
			return
		}

		// 如果找不到指定版本的处理器，尝试向下兼容
		compatibleHandler := m.findCompatibleHandler(version, handlers)
		if compatibleHandler != nil {
			c.Header("Warning", fmt.Sprintf(`299 - "Using compatible version handler"`,))
			compatibleHandler(c)
			return
		}

		// 没有找到兼容的处理器
		response.NotFound(c, "Endpoint not available in this version")
	}
}

// findCompatibleHandler 查找兼容的处理器
func (m *APIVersionManager) findCompatibleHandler(requestedVersion string, handlers map[string]gin.HandlerFunc) gin.HandlerFunc {
	// 获取版本号
	requestedNum := m.extractVersionNumber(requestedVersion)
	if requestedNum == 0 {
		return nil
	}

	// 按版本号降序查找
	var availableVersions []string
	for version := range handlers {
		availableVersions = append(availableVersions, version)
	}

	sort.Slice(availableVersions, func(i, j int) bool {
		return m.extractVersionNumber(availableVersions[i]) > m.extractVersionNumber(availableVersions[j])
	})

	// 查找最高的兼容版本
	for _, version := range availableVersions {
		versionNum := m.extractVersionNumber(version)
		if versionNum <= requestedNum {
			return handlers[version]
		}
	}

	return nil
}

// extractVersionNumber 提取版本号
func (m *APIVersionManager) extractVersionNumber(version string) int {
	if strings.HasPrefix(version, "v") {
		if num, err := strconv.Atoi(version[1:]); err == nil {
			return num
		}
	}
	return 0
}

// getLatestVersion 获取最新版本
func (m *APIVersionManager) getLatestVersion() string {
	var latest string
	latestNum := 0

	for version := range m.versions {
		num := m.extractVersionNumber(version)
		if num > latestNum {
			latestNum = num
			latest = version
		}
	}

	return latest
}

// GetVersionInfo 获取版本信息
func (m *APIVersionManager) GetVersionInfo() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.NewBuilder(c).
			Data(m.versions).
			Message("API versions retrieved successfully").
			OK()
	}
}

// GetVersionStatus 获取指定版本状态
func (m *APIVersionManager) GetVersionStatus(version string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if versionInfo, exists := m.versions[version]; exists {
			response.NewBuilder(c).
				Data(versionInfo).
				Message("Version information retrieved successfully").
				OK()
		} else {
			response.NotFound(c, "Version not found")
		}
	}
}

// MigrationGuide 迁移指南中间件
func (m *APIVersionManager) MigrationGuide() gin.HandlerFunc {
	return func(c *gin.Context) {
		from := c.Query("from")
		to := c.Query("to")

		if from == "" || to == "" {
			response.BadRequest(c, "Missing parameters", "Both 'from' and 'to' version parameters are required")
			return
		}

		guide := m.generateMigrationGuide(from, to)
		response.NewBuilder(c).
			Data(guide).
			Message("Migration guide generated successfully").
			OK()
	}
}

// generateMigrationGuide 生成迁移指南
func (m *APIVersionManager) generateMigrationGuide(from, to string) map[string]interface{} {
	guide := map[string]interface{}{
		"from_version": from,
		"to_version":   to,
		"steps":        []string{},
		"breaking_changes": []string{},
		"new_features": []string{},
		"examples":     map[string]interface{}{},
	}

	fromInfo, fromExists := m.versions[from]
	toInfo, toExists := m.versions[to]

	if !fromExists || !toExists {
		guide["error"] = "One or both versions not found"
		return guide
	}

	// 生成迁移步骤
	steps := []string{
		fmt.Sprintf("Update API base URL from /api/%s to /api/%s", from, to),
		"Update request headers to include new API-Version",
		"Review and test all API endpoints",
		"Update error handling for new error format",
	}

	if toInfo.BreakingChanges != nil {
		guide["breaking_changes"] = toInfo.BreakingChanges
		steps = append(steps, "Address breaking changes listed below")
	}

	guide["steps"] = steps

	// 新功能
	if toInfo.Features != nil {
		var newFeatures []string
		for _, feature := range toInfo.Features {
			isNew := true
			if fromInfo.Features != nil {
				for _, oldFeature := range fromInfo.Features {
					if feature == oldFeature {
						isNew = false
						break
					}
				}
			}
			if isNew {
				newFeatures = append(newFeatures, feature)
			}
		}
		guide["new_features"] = newFeatures
	}

	// 示例
	guide["examples"] = map[string]interface{}{
		"old_request": map[string]interface{}{
			"url":     fmt.Sprintf("/api/%s/auth/login", from),
			"headers": map[string]string{"Content-Type": "application/json"},
		},
		"new_request": map[string]interface{}{
			"url": fmt.Sprintf("/api/%s/auth/login", to),
			"headers": map[string]string{
				"Content-Type": "application/json",
				"API-Version":  to,
			},
		},
	}

	return guide
}

// VersionCompatibility 版本兼容性检查
func (m *APIVersionManager) VersionCompatibility() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientVersion := c.Query("client_version")
		if clientVersion == "" {
			response.BadRequest(c, "Missing client version", "client_version parameter is required")
			return
		}

		compatibility := m.checkCompatibility(clientVersion)
		response.NewBuilder(c).
			Data(compatibility).
			Message("Compatibility check completed").
			OK()
	}
}

// checkCompatibility 检查兼容性
func (m *APIVersionManager) checkCompatibility(clientVersion string) map[string]interface{} {
	result := map[string]interface{}{
		"client_version":     clientVersion,
		"server_versions":    m.config.SupportedVersions,
		"compatible":         false,
		"recommended_version": m.getLatestVersion(),
		"warnings":          []string{},
		"required_actions":  []string{},
	}

	// 检查是否在支持的版本中
	if m.isVersionSupported(clientVersion) {
		result["compatible"] = true

		// 检查是否弃用
		if versionInfo, exists := m.versions[clientVersion]; exists {
			if versionInfo.Status == "deprecated" {
				result["warnings"] = append(result["warnings"].([]string),
					"Your client version is deprecated and will be sunset soon")
				result["required_actions"] = append(result["required_actions"].([]string),
					fmt.Sprintf("Upgrade to version %s before sunset date", m.getLatestVersion()))
			}
		}
	} else {
		result["required_actions"] = append(result["required_actions"].([]string),
			"Upgrade your client to a supported API version")
	}

	return result
}

// RegisterVersion 注册版本
func (m *APIVersionManager) RegisterVersion(version string, info *VersionInfo) {
	m.versions[version] = info
	if !m.isVersionSupported(version) {
		m.config.SupportedVersions = append(m.config.SupportedVersions, version)
	}
}

// GetManager 获取全局版本管理器实例
var globalVersionManager *APIVersionManager

func GetManager() *APIVersionManager {
	if globalVersionManager == nil {
		globalVersionManager = NewAPIVersionManager(DefaultVersionConfig())
	}
	return globalVersionManager
}

// InitVersionManager 初始化版本管理器
func InitVersionManager(config VersionConfig) {
	globalVersionManager = NewAPIVersionManager(config)
}