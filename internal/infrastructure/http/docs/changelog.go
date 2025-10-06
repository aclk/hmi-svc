package docs

import (
	"fmt"
	"sort"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// ChangelogConfig 变更日志配置
type ChangelogConfig struct {
	AutoGenerate     bool
	TrackBreaking    bool
	TrackDeprecation bool
	OutputFormat     string // json, markdown, html
	IncludeExamples  bool
	GroupByCategory  bool
}

// DefaultChangelogConfig 默认变更日志配置
func DefaultChangelogConfig() ChangelogConfig {
	return ChangelogConfig{
		AutoGenerate:     true,
		TrackBreaking:    true,
		TrackDeprecation: true,
		OutputFormat:     "json",
		IncludeExamples:  true,
		GroupByCategory:  true,
	}
}

// Changelog 变更日志
type Changelog struct {
	Version     string       `json:"version"`
	ReleaseDate time.Time    `json:"release_date"`
	Summary     string       `json:"summary"`
	Changes     []Change     `json:"changes"`
	Breaking    []Change     `json:"breaking_changes,omitempty"`
	Deprecated  []Change     `json:"deprecated,omitempty"`
	Migration   *Migration   `json:"migration,omitempty"`
	Contributors []string    `json:"contributors,omitempty"`
}

// Change 变更记录
type Change struct {
	Type        string      `json:"type"`        // added, changed, deprecated, removed, fixed, security
	Category    string      `json:"category"`    // endpoint, model, authentication, etc.
	Description string      `json:"description"`
	Impact      string      `json:"impact"`      // major, minor, patch
	Path        string      `json:"path,omitempty"`
	Method      string      `json:"method,omitempty"`
	Before      interface{} `json:"before,omitempty"`
	After       interface{} `json:"after,omitempty"`
	Example     interface{} `json:"example,omitempty"`
	Reason      string      `json:"reason,omitempty"`
}

// Migration 迁移指南
type Migration struct {
	FromVersion    string              `json:"from_version"`
	ToVersion      string              `json:"to_version"`
	AutoMigration  bool                `json:"auto_migration"`
	Steps          []MigrationStep     `json:"steps"`
	CodeExamples   map[string]Example  `json:"code_examples,omitempty"`
	TestingGuide   []string            `json:"testing_guide,omitempty"`
	RollbackSteps  []string            `json:"rollback_steps,omitempty"`
}

// MigrationStep 迁移步骤
type MigrationStep struct {
	Order       int         `json:"order"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Required    bool        `json:"required"`
	Automated   bool        `json:"automated"`
	Script      string      `json:"script,omitempty"`
	Validation  string      `json:"validation,omitempty"`
	Example     interface{} `json:"example,omitempty"`
}

// ChangelogManager 变更日志管理器
type ChangelogManager struct {
	config     ChangelogConfig
	changelogs map[string]*Changelog
	comparer   *APIComparer
}

// APIComparer API比较器
type APIComparer struct {
	previousSpec *SwaggerSpec
	currentSpec  *SwaggerSpec
}

// NewChangelogManager 创建变更日志管理器
func NewChangelogManager(config ChangelogConfig) *ChangelogManager {
	return &ChangelogManager{
		config:     config,
		changelogs: make(map[string]*Changelog),
		comparer:   &APIComparer{},
	}
}

// GenerateChangelog 生成变更日志
func (cm *ChangelogManager) GenerateChangelog(version string, previousSpec, currentSpec *SwaggerSpec) *Changelog {
	cm.comparer.previousSpec = previousSpec
	cm.comparer.currentSpec = currentSpec

	changelog := &Changelog{
		Version:     version,
		ReleaseDate: time.Now(),
		Changes:     make([]Change, 0),
		Breaking:    make([]Change, 0),
		Deprecated:  make([]Change, 0),
	}

	// 比较API规范
	changes := cm.comparer.Compare()

	// 分类变更
	for _, change := range changes {
		changelog.Changes = append(changelog.Changes, change)

		if change.Impact == "major" {
			changelog.Breaking = append(changelog.Breaking, change)
		}

		if change.Type == "deprecated" {
			changelog.Deprecated = append(changelog.Deprecated, change)
		}
	}

	// 生成迁移指南
	if len(changelog.Breaking) > 0 {
		changelog.Migration = cm.generateMigrationGuide(version, changelog.Breaking)
	}

	// 生成摘要
	changelog.Summary = cm.generateSummary(changelog)

	cm.changelogs[version] = changelog
	return changelog
}

// Compare 比较API规范
func (ac *APIComparer) Compare() []Change {
	var changes []Change

	if ac.previousSpec == nil {
		// 首次发布，所有端点都是新增的
		for path, methods := range ac.currentSpec.Paths {
			for method, operation := range methods {
				changes = append(changes, Change{
					Type:        "added",
					Category:    "endpoint",
					Description: fmt.Sprintf("Added new endpoint %s %s", method, path),
					Impact:      "minor",
					Path:        path,
					Method:      method,
					After:       operation,
				})
			}
		}
		return changes
	}

	// 比较路径
	changes = append(changes, ac.comparePaths()...)

	// 比较模型定义
	changes = append(changes, ac.compareDefinitions()...)

	// 比较安全定义
	changes = append(changes, ac.compareSecurityDefinitions()...)

	return changes
}

// comparePaths 比较路径
func (ac *APIComparer) comparePaths() []Change {
	var changes []Change

	// 查找新增和修改的路径
	for path, currentMethods := range ac.currentSpec.Paths {
		if previousMethods, exists := ac.previousSpec.Paths[path]; exists {
			// 路径存在，比较方法
			changes = append(changes, ac.compareMethods(path, previousMethods, currentMethods)...)
		} else {
			// 新增路径
			for method, operation := range currentMethods {
				changes = append(changes, Change{
					Type:        "added",
					Category:    "endpoint",
					Description: fmt.Sprintf("Added new endpoint %s %s", method, path),
					Impact:      "minor",
					Path:        path,
					Method:      method,
					After:       operation,
				})
			}
		}
	}

	// 查找删除的路径
	for path, previousMethods := range ac.previousSpec.Paths {
		if _, exists := ac.currentSpec.Paths[path]; !exists {
			for method := range previousMethods {
				changes = append(changes, Change{
					Type:        "removed",
					Category:    "endpoint",
					Description: fmt.Sprintf("Removed endpoint %s %s", method, path),
					Impact:      "major",
					Path:        path,
					Method:      method,
					Before:      previousMethods[method],
					Reason:      "Endpoint deprecated and removed",
				})
			}
		}
	}

	return changes
}

// compareMethods 比较方法
func (ac *APIComparer) compareMethods(path string, previousMethods, currentMethods map[string]Operation) []Change {
	var changes []Change

	// 查找新增和修改的方法
	for method, currentOp := range currentMethods {
		if previousOp, exists := previousMethods[method]; exists {
			// 方法存在，比较操作
			changes = append(changes, ac.compareOperations(path, method, previousOp, currentOp)...)
		} else {
			// 新增方法
			changes = append(changes, Change{
				Type:        "added",
				Category:    "endpoint",
				Description: fmt.Sprintf("Added new method %s to %s", method, path),
				Impact:      "minor",
				Path:        path,
				Method:      method,
				After:       currentOp,
			})
		}
	}

	// 查找删除的方法
	for method, previousOp := range previousMethods {
		if _, exists := currentMethods[method]; !exists {
			changes = append(changes, Change{
				Type:        "removed",
				Category:    "endpoint",
				Description: fmt.Sprintf("Removed method %s from %s", method, path),
				Impact:      "major",
				Path:        path,
				Method:      method,
				Before:      previousOp,
			})
		}
	}

	return changes
}

// compareOperations 比较操作
func (ac *APIComparer) compareOperations(path, method string, previousOp, currentOp Operation) []Change {
	var changes []Change

	// 比较弃用状态
	if !previousOp.Deprecated && currentOp.Deprecated {
		changes = append(changes, Change{
			Type:        "deprecated",
			Category:    "endpoint",
			Description: fmt.Sprintf("Deprecated endpoint %s %s", method, path),
			Impact:      "minor",
			Path:        path,
			Method:      method,
			Before:      previousOp,
			After:       currentOp,
		})
	}

	// 比较参数
	changes = append(changes, ac.compareParameters(path, method, previousOp.Parameters, currentOp.Parameters)...)

	// 比较响应
	changes = append(changes, ac.compareResponses(path, method, previousOp.Responses, currentOp.Responses)...)

	return changes
}

// compareParameters 比较参数
func (ac *APIComparer) compareParameters(path, method string, previousParams, currentParams []Parameter) []Change {
	var changes []Change

	// 创建参数映射
	prevParamMap := make(map[string]Parameter)
	for _, param := range previousParams {
		prevParamMap[param.Name] = param
	}

	currParamMap := make(map[string]Parameter)
	for _, param := range currentParams {
		currParamMap[param.Name] = param
	}

	// 查找新增和修改的参数
	for name, currentParam := range currParamMap {
		if previousParam, exists := prevParamMap[name]; exists {
			// 参数存在，检查是否有变化
			if ac.isParameterChanged(previousParam, currentParam) {
				impact := "minor"
				if previousParam.Required != currentParam.Required && currentParam.Required {
					impact = "major"
				}

				changes = append(changes, Change{
					Type:        "changed",
					Category:    "parameter",
					Description: fmt.Sprintf("Modified parameter '%s' in %s %s", name, method, path),
					Impact:      impact,
					Path:        path,
					Method:      method,
					Before:      previousParam,
					After:       currentParam,
				})
			}
		} else {
			// 新增参数
			impact := "minor"
			if currentParam.Required {
				impact = "major"
			}

			changes = append(changes, Change{
				Type:        "added",
				Category:    "parameter",
				Description: fmt.Sprintf("Added parameter '%s' to %s %s", name, method, path),
				Impact:      impact,
				Path:        path,
				Method:      method,
				After:       currentParam,
			})
		}
	}

	// 查找删除的参数
	for name, previousParam := range prevParamMap {
		if _, exists := currParamMap[name]; !exists {
			changes = append(changes, Change{
				Type:        "removed",
				Category:    "parameter",
				Description: fmt.Sprintf("Removed parameter '%s' from %s %s", name, method, path),
				Impact:      "major",
				Path:        path,
				Method:      method,
				Before:      previousParam,
			})
		}
	}

	return changes
}

// compareResponses 比较响应
func (ac *APIComparer) compareResponses(path, method string, previousResponses, currentResponses map[string]Response) []Change {
	var changes []Change

	// 查找新增和修改的响应
	for code, currentResp := range currentResponses {
		if previousResp, exists := previousResponses[code]; exists {
			// 响应存在，检查是否有变化
			if ac.isResponseChanged(previousResp, currentResp) {
				changes = append(changes, Change{
					Type:        "changed",
					Category:    "response",
					Description: fmt.Sprintf("Modified response %s for %s %s", code, method, path),
					Impact:      "minor",
					Path:        path,
					Method:      method,
					Before:      previousResp,
					After:       currentResp,
				})
			}
		} else {
			// 新增响应
			changes = append(changes, Change{
				Type:        "added",
				Category:    "response",
				Description: fmt.Sprintf("Added response %s for %s %s", code, method, path),
				Impact:      "minor",
				Path:        path,
				Method:      method,
				After:       currentResp,
			})
		}
	}

	// 查找删除的响应
	for code, previousResp := range previousResponses {
		if _, exists := currentResponses[code]; !exists {
			changes = append(changes, Change{
				Type:        "removed",
				Category:    "response",
				Description: fmt.Sprintf("Removed response %s from %s %s", code, method, path),
				Impact:      "major",
				Path:        path,
				Method:      method,
				Before:      previousResp,
			})
		}
	}

	return changes
}

// compareDefinitions 比较定义
func (ac *APIComparer) compareDefinitions() []Change {
	var changes []Change

	// 查找新增和修改的定义
	for name, currentDef := range ac.currentSpec.Definitions {
		if previousDef, exists := ac.previousSpec.Definitions[name]; exists {
			// 定义存在，检查是否有变化
			if ac.isDefinitionChanged(previousDef, currentDef) {
				changes = append(changes, Change{
					Type:        "changed",
					Category:    "model",
					Description: fmt.Sprintf("Modified model definition '%s'", name),
					Impact:      "minor",
					Before:      previousDef,
					After:       currentDef,
				})
			}
		} else {
			// 新增定义
			changes = append(changes, Change{
				Type:        "added",
				Category:    "model",
				Description: fmt.Sprintf("Added new model definition '%s'", name),
				Impact:      "minor",
				After:       currentDef,
			})
		}
	}

	// 查找删除的定义
	for name, previousDef := range ac.previousSpec.Definitions {
		if _, exists := ac.currentSpec.Definitions[name]; !exists {
			changes = append(changes, Change{
				Type:        "removed",
				Category:    "model",
				Description: fmt.Sprintf("Removed model definition '%s'", name),
				Impact:      "major",
				Before:      previousDef,
			})
		}
	}

	return changes
}

// compareSecurityDefinitions 比较安全定义
func (ac *APIComparer) compareSecurityDefinitions() []Change {
	var changes []Change

	// 简化实现，仅检查新增和删除
	for name := range ac.currentSpec.SecurityDefinitions {
		if _, exists := ac.previousSpec.SecurityDefinitions[name]; !exists {
			changes = append(changes, Change{
				Type:        "added",
				Category:    "security",
				Description: fmt.Sprintf("Added security definition '%s'", name),
				Impact:      "minor",
			})
		}
	}

	for name := range ac.previousSpec.SecurityDefinitions {
		if _, exists := ac.currentSpec.SecurityDefinitions[name]; !exists {
			changes = append(changes, Change{
				Type:        "removed",
				Category:    "security",
				Description: fmt.Sprintf("Removed security definition '%s'", name),
				Impact:      "major",
			})
		}
	}

	return changes
}

// 辅助方法

// isParameterChanged 检查参数是否变化
func (ac *APIComparer) isParameterChanged(prev, curr Parameter) bool {
	return prev.Type != curr.Type ||
		prev.Required != curr.Required ||
		prev.In != curr.In ||
		prev.Description != curr.Description
}

// isResponseChanged 检查响应是否变化
func (ac *APIComparer) isResponseChanged(prev, curr Response) bool {
	return prev.Description != curr.Description ||
		!ac.isSchemaSame(prev.Schema, curr.Schema)
}

// isDefinitionChanged 检查定义是否变化
func (ac *APIComparer) isDefinitionChanged(prev, curr Definition) bool {
	return prev.Type != curr.Type ||
		len(prev.Properties) != len(curr.Properties) ||
		len(prev.Required) != len(curr.Required)
}

// isSchemaSame 检查模式是否相同
func (ac *APIComparer) isSchemaSame(prev, curr *Schema) bool {
	if prev == nil && curr == nil {
		return true
	}
	if prev == nil || curr == nil {
		return false
	}
	return prev.Type == curr.Type && prev.Ref == curr.Ref
}

// generateMigrationGuide 生成迁移指南
func (cm *ChangelogManager) generateMigrationGuide(version string, breakingChanges []Change) *Migration {
	migration := &Migration{
		ToVersion:     version,
		AutoMigration: false,
		Steps:         make([]MigrationStep, 0),
		CodeExamples:  make(map[string]Example),
		TestingGuide:  make([]string, 0),
		RollbackSteps: make([]string, 0),
	}

	// 根据breaking changes生成迁移步骤
	order := 1
	for _, change := range breakingChanges {
		step := MigrationStep{
			Order:       order,
			Title:       fmt.Sprintf("Handle %s change", change.Type),
			Description: change.Description,
			Required:    true,
			Automated:   false,
		}

		switch change.Category {
		case "endpoint":
			if change.Type == "removed" {
				step.Description = fmt.Sprintf("Update client code to remove calls to %s %s", change.Method, change.Path)
				step.Validation = fmt.Sprintf("Ensure no code references the removed endpoint %s %s", change.Method, change.Path)
			}
		case "parameter":
			if change.Type == "added" {
				step.Description = fmt.Sprintf("Add required parameter '%s' to all calls to %s %s", change.Path, change.Method, change.Path)
			} else if change.Type == "removed" {
				step.Description = fmt.Sprintf("Remove parameter from calls to %s %s", change.Method, change.Path)
			}
		}

		migration.Steps = append(migration.Steps, step)
		order++
	}

	// 添加测试指南
	migration.TestingGuide = []string{
		"Run full test suite to ensure compatibility",
		"Test all affected endpoints manually",
		"Verify error handling for changed responses",
		"Check integration tests pass",
	}

	return migration
}

// generateSummary 生成摘要
func (cm *ChangelogManager) generateSummary(changelog *Changelog) string {
	added := 0
	changed := 0
	deprecated := 0
	removed := 0

	for _, change := range changelog.Changes {
		switch change.Type {
		case "added":
			added++
		case "changed":
			changed++
		case "deprecated":
			deprecated++
		case "removed":
			removed++
		}
	}

	summary := fmt.Sprintf("Version %s includes ", changelog.Version)
	parts := []string{}

	if added > 0 {
		parts = append(parts, fmt.Sprintf("%d new features", added))
	}
	if changed > 0 {
		parts = append(parts, fmt.Sprintf("%d improvements", changed))
	}
	if deprecated > 0 {
		parts = append(parts, fmt.Sprintf("%d deprecations", deprecated))
	}
	if removed > 0 {
		parts = append(parts, fmt.Sprintf("%d removals", removed))
	}

	if len(parts) == 0 {
		return summary + "minor updates and bug fixes."
	}

	for i, part := range parts {
		if i == len(parts)-1 && i > 0 {
			summary += " and " + part
		} else if i > 0 {
			summary += ", " + part
		} else {
			summary += part
		}
	}

	summary += "."

	if len(changelog.Breaking) > 0 {
		summary += fmt.Sprintf(" This release includes %d breaking changes that require migration.", len(changelog.Breaking))
	}

	return summary
}

// GetChangelog 获取变更日志中间件
func (cm *ChangelogManager) GetChangelog() gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.Param("version")

		if version == "" {
			// 返回所有版本的变更日志
			var changelogs []*Changelog
			for _, changelog := range cm.changelogs {
				changelogs = append(changelogs, changelog)
			}

			// 按版本排序
			sort.Slice(changelogs, func(i, j int) bool {
				return changelogs[i].ReleaseDate.After(changelogs[j].ReleaseDate)
			})

			response.NewBuilder(c).
				Data(changelogs).
				Message("Changelogs retrieved successfully").
				OK()
			return
		}

		if changelog, exists := cm.changelogs[version]; exists {
			response.NewBuilder(c).
			Data(changelog).
			Message("Changelog retrieved successfully").
			OK()
		} else {
			response.NotFound(c, "Changelog not found for version "+version)
		}
	}
}

// GetMigrationGuide 获取迁移指南中间件
func (cm *ChangelogManager) GetMigrationGuide() gin.HandlerFunc {
	return func(c *gin.Context) {
		from := c.Query("from")
		to := c.Query("to")

		if from == "" || to == "" {
			response.BadRequest(c, "Missing parameters", "Both 'from' and 'to' version parameters are required")
			return
		}

		// 查找目标版本的变更日志
		if changelog, exists := cm.changelogs[to]; exists && changelog.Migration != nil {
			changelog.Migration.FromVersion = from
			response.NewBuilder(c).
				Data(changelog.Migration).
				Message("Migration guide retrieved successfully").
				OK()
		} else {
			// 生成动态迁移指南
			guide := cm.generateMigrationGuide(to, []Change{})
			guide.FromVersion = from
			response.NewBuilder(c).
				Data(guide).
				Message("Migration guide generated successfully").
				OK()
		}
	}
}