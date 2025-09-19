package docs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// SwaggerConfig Swagger配置
type SwaggerConfig struct {
	Title          string
	Description    string
	Version        string
	Host           string
	BasePath       string
	Schemes        []string
	ContactName    string
	ContactEmail   string
	ContactURL     string
	LicenseName    string
	LicenseURL     string
	TermsOfService string
	SecurityDefs   map[string]SecurityDefinition
}

// DefaultSwaggerConfig 默认Swagger配置
func DefaultSwaggerConfig() SwaggerConfig {
	return SwaggerConfig{
		Title:          "VLM HMI Backend API",
		Description:    "Vertical Lift Module Human-Machine Interface Backend API Documentation",
		Version:        "2.0.0",
		Host:           "localhost:8080",
		BasePath:       "/api/v1",
		Schemes:        []string{"http", "https"},
		ContactName:    "VLM HMI Team",
		ContactEmail:   "support@vlm-hmi.com",
		ContactURL:     "https://vlm-hmi.com/support",
		LicenseName:    "MIT",
		LicenseURL:     "https://opensource.org/licenses/MIT",
		TermsOfService: "https://vlm-hmi.com/terms",
		SecurityDefs: map[string]SecurityDefinition{
			"ApiKeyAuth": {
				Type: "apiKey",
				In:   "header",
				Name: "Authorization",
			},
			"BearerAuth": {
				Type:         "http",
				Scheme:       "bearer",
				BearerFormat: "JWT",
			},
		},
	}
}

// SecurityDefinition 安全定义
type SecurityDefinition struct {
	Type         string `json:"type"`
	In           string `json:"in,omitempty"`
	Name         string `json:"name,omitempty"`
	Scheme       string `json:"scheme,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty"`
	Description  string `json:"description,omitempty"`
}

// SwaggerSpec Swagger规范
type SwaggerSpec struct {
	Swagger             string                            `json:"swagger"`
	Info                SwaggerInfo                       `json:"info"`
	Host                string                            `json:"host"`
	BasePath            string                            `json:"basePath"`
	Schemes             []string                          `json:"schemes"`
	Consumes            []string                          `json:"consumes"`
	Produces            []string                          `json:"produces"`
	Paths               map[string]map[string]Operation   `json:"paths"`
	Definitions         map[string]Definition             `json:"definitions"`
	SecurityDefinitions map[string]SecurityDefinition    `json:"securityDefinitions"`
	Security            []map[string][]string             `json:"security,omitempty"`
	Tags                []Tag                             `json:"tags"`
}

// SwaggerInfo Swagger信息
type SwaggerInfo struct {
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	Version        string  `json:"version"`
	TermsOfService string  `json:"termsOfService,omitempty"`
	Contact        Contact `json:"contact,omitempty"`
	License        License `json:"license,omitempty"`
}

// Contact 联系信息
type Contact struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	URL   string `json:"url,omitempty"`
}

// License 许可证信息
type License struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Operation API操作
type Operation struct {
	Tags        []string              `json:"tags,omitempty"`
	Summary     string                `json:"summary,omitempty"`
	Description string                `json:"description,omitempty"`
	OperationID string                `json:"operationId,omitempty"`
	Consumes    []string              `json:"consumes,omitempty"`
	Produces    []string              `json:"produces,omitempty"`
	Parameters  []Parameter           `json:"parameters,omitempty"`
	Responses   map[string]Response   `json:"responses"`
	Security    []map[string][]string `json:"security,omitempty"`
	Deprecated  bool                  `json:"deprecated,omitempty"`
}

// Parameter 参数定义
type Parameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required,omitempty"`
	Type        string      `json:"type,omitempty"`
	Format      string      `json:"format,omitempty"`
	Schema      *Schema     `json:"schema,omitempty"`
	Items       *Items      `json:"items,omitempty"`
	Enum        []string    `json:"enum,omitempty"`
	Default     interface{} `json:"default,omitempty"`
	Example     interface{} `json:"example,omitempty"`
}

// Response 响应定义
type Response struct {
	Description string             `json:"description"`
	Schema      *Schema            `json:"schema,omitempty"`
	Headers     map[string]Header  `json:"headers,omitempty"`
	Examples    map[string]Example `json:"examples,omitempty"`
}

// Schema 模式定义
type Schema struct {
	Type                 string             `json:"type,omitempty"`
	Format               string             `json:"format,omitempty"`
	Title                string             `json:"title,omitempty"`
	Description          string             `json:"description,omitempty"`
	Default              interface{}        `json:"default,omitempty"`
	Example              interface{}        `json:"example,omitempty"`
	Required             []string           `json:"required,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	AdditionalProperties interface{}        `json:"additionalProperties,omitempty"`
	Ref                  string             `json:"$ref,omitempty"`
	AllOf                []*Schema          `json:"allOf,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty"`
	AnyOf                []*Schema          `json:"anyOf,omitempty"`
	Enum                 []interface{}      `json:"enum,omitempty"`
	Minimum              *float64           `json:"minimum,omitempty"`
	Maximum              *float64           `json:"maximum,omitempty"`
	MinLength            *int               `json:"minLength,omitempty"`
	MaxLength            *int               `json:"maxLength,omitempty"`
	Pattern              string             `json:"pattern,omitempty"`
}

// Definition 定义
type Definition struct {
	Type       string             `json:"type,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Required   []string           `json:"required,omitempty"`
	Example    interface{}        `json:"example,omitempty"`
}

// Header 头部定义
type Header struct {
	Type        string      `json:"type"`
	Format      string      `json:"format,omitempty"`
	Description string      `json:"description,omitempty"`
	Default     interface{} `json:"default,omitempty"`
}

// Example 示例
type Example struct {
	Value interface{} `json:"value"`
}

// Items 数组项定义
type Items struct {
	Type   string  `json:"type"`
	Format string  `json:"format,omitempty"`
	Items  *Items  `json:"items,omitempty"`
	Enum   []string `json:"enum,omitempty"`
}

// Tag 标签
type Tag struct {
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	ExternalDocs *ExternalDocs `json:"externalDocs,omitempty"`
}

// ExternalDocs 外部文档
type ExternalDocs struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

// APIDoc API文档生成器
type APIDoc struct {
	config SwaggerConfig
	spec   *SwaggerSpec
	routes map[string]map[string]RouteInfo
}

// RouteInfo 路由信息
type RouteInfo struct {
	Method      string
	Path        string
	Handler     string
	Summary     string
	Description string
	Tags        []string
	Parameters  []Parameter
	Responses   map[string]Response
	Security    []map[string][]string
	Deprecated  bool
}

// NewAPIDoc 创建API文档生成器
func NewAPIDoc(config SwaggerConfig) *APIDoc {
	return &APIDoc{
		config: config,
		routes: make(map[string]map[string]RouteInfo),
		spec: &SwaggerSpec{
			Swagger:  "2.0",
			Schemes:  config.Schemes,
			Consumes: []string{"application/json"},
			Produces: []string{"application/json"},
			Info: SwaggerInfo{
				Title:          config.Title,
				Description:    config.Description,
				Version:        config.Version,
				TermsOfService: config.TermsOfService,
				Contact: Contact{
					Name:  config.ContactName,
					Email: config.ContactEmail,
					URL:   config.ContactURL,
				},
				License: License{
					Name: config.LicenseName,
					URL:  config.LicenseURL,
				},
			},
			Host:                config.Host,
			BasePath:            config.BasePath,
			Paths:               make(map[string]map[string]Operation),
			Definitions:         make(map[string]Definition),
			SecurityDefinitions: config.SecurityDefs,
			Tags: []Tag{
				{Name: "认证", Description: "用户认证和授权相关接口"},
				{Name: "机器管理", Description: "机器设备管理和控制接口"},
				{Name: "仓储管理", Description: "仓库和库存管理接口"},
				{Name: "系统管理", Description: "系统配置和用户管理接口"},
				{Name: "集成服务", Description: "第三方系统集成接口"},
				{Name: "健康检查", Description: "系统健康和监控接口"},
			},
		},
	}
}

// AddRoute 添加路由
func (d *APIDoc) AddRoute(info RouteInfo) {
	if d.routes[info.Path] == nil {
		d.routes[info.Path] = make(map[string]RouteInfo)
	}
	d.routes[info.Path][strings.ToLower(info.Method)] = info
}

// GenerateSpec 生成Swagger规范
func (d *APIDoc) GenerateSpec() *SwaggerSpec {
	// 重置paths
	d.spec.Paths = make(map[string]map[string]Operation)

	// 生成路径
	for path, methods := range d.routes {
		operations := make(map[string]Operation)
		for method, info := range methods {
			operations[method] = Operation{
				Tags:        info.Tags,
				Summary:     info.Summary,
				Description: info.Description,
				OperationID: generateOperationID(method, path),
				Parameters:  info.Parameters,
				Responses:   info.Responses,
				Security:    info.Security,
				Deprecated:  info.Deprecated,
			}
		}
		d.spec.Paths[path] = operations
	}

	// 生成通用定义
	d.generateCommonDefinitions()

	return d.spec
}

// generateCommonDefinitions 生成通用定义
func (d *APIDoc) generateCommonDefinitions() {
	// 标准响应格式
	d.spec.Definitions["Response"] = Definition{
		Type: "object",
		Properties: map[string]*Schema{
			"success": {
				Type:        "boolean",
				Description: "请求是否成功",
				Example:     true,
			},
			"message": {
				Type:        "string",
				Description: "响应消息",
				Example:     "操作成功",
			},
			"data": {
				Type:        "object",
				Description: "响应数据",
			},
			"meta": {
				Ref: "#/definitions/ResponseMeta",
			},
		},
		Required: []string{"success", "message"},
	}

	// 响应元数据
	d.spec.Definitions["ResponseMeta"] = Definition{
		Type: "object",
		Properties: map[string]*Schema{
			"request_id": {
				Type:        "string",
				Description: "请求ID",
				Example:     "req_123456789",
			},
			"timestamp": {
				Type:        "string",
				Format:      "date-time",
				Description: "响应时间戳",
				Example:     time.Now().Format(time.RFC3339),
			},
			"version": {
				Type:        "string",
				Description: "API版本",
				Example:     "v1",
			},
		},
	}

	// 分页信息
	d.spec.Definitions["Pagination"] = Definition{
		Type: "object",
		Properties: map[string]*Schema{
			"page": {
				Type:        "integer",
				Description: "当前页码",
				Example:     1,
			},
			"size": {
				Type:        "integer",
				Description: "每页大小",
				Example:     10,
			},
			"total": {
				Type:        "integer",
				Description: "总记录数",
				Example:     100,
			},
			"pages": {
				Type:        "integer",
				Description: "总页数",
				Example:     10,
			},
		},
	}

	// 错误响应
	d.spec.Definitions["ErrorResponse"] = Definition{
		Type: "object",
		Properties: map[string]*Schema{
			"success": {
				Type:    "boolean",
				Example: false,
			},
			"message": {
				Type:        "string",
				Description: "错误消息",
				Example:     "请求参数错误",
			},
			"errors": {
				Type: "array",
				Items: &Schema{
					Ref: "#/definitions/ErrorDetail",
				},
			},
		},
	}

	// 错误详情
	d.spec.Definitions["ErrorDetail"] = Definition{
		Type: "object",
		Properties: map[string]*Schema{
			"code": {
				Type:        "string",
				Description: "错误代码",
				Example:     "VALIDATION_ERROR",
			},
			"message": {
				Type:        "string",
				Description: "错误消息",
				Example:     "用户名不能为空",
			},
			"field": {
				Type:        "string",
				Description: "错误字段",
				Example:     "username",
			},
		},
	}
}

// generateOperationID 生成操作ID
func generateOperationID(method, path string) string {
	// 移除路径参数
	cleanPath := strings.ReplaceAll(path, "{", "")
	cleanPath = strings.ReplaceAll(cleanPath, "}", "")

	// 分割路径
	parts := strings.Split(cleanPath, "/")
	var pathParts []string
	for _, part := range parts {
		if part != "" && part != "api" && !strings.HasPrefix(part, "v") {
			pathParts = append(pathParts, strings.Title(part))
		}
	}

	return strings.ToLower(method) + strings.Join(pathParts, "")
}

// SwaggerUI Swagger UI中间件
func SwaggerUI(config SwaggerConfig, doc *APIDoc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Swagger JSON端点
		if c.Request.URL.Path == "/swagger/doc.json" {
			spec := doc.GenerateSpec()
			c.JSON(http.StatusOK, spec)
			return
		}

		// Swagger UI HTML
		if c.Request.URL.Path == "/swagger/index.html" || c.Request.URL.Path == "/swagger/" {
			html := generateSwaggerHTML(config)
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
			return
		}

		c.Next()
	}
}

// generateSwaggerHTML 生成Swagger UI HTML
func generateSwaggerHTML(config SwaggerConfig) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>%s - Swagger UI</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui.css" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '/swagger/doc.json',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                docExpansion: "none",
                operationsSorter: "alpha",
                tagsSorter: "alpha",
                filter: true,
                showRequestHeaders: true,
                showCommonExtensions: true
            })
        }
    </script>
</body>
</html>`, config.Title)
}

// ReDoc ReDoc文档中间件
func ReDoc(config SwaggerConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/redoc" || c.Request.URL.Path == "/redoc/" {
			html := generateReDocHTML(config)
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
			return
		}
		c.Next()
	}
}

// generateReDocHTML 生成ReDoc HTML
func generateReDocHTML(config SwaggerConfig) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>%s - ReDoc</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link href="https://fonts.googleapis.com/css?family=Montserrat:300,400,700|Roboto:300,400,700" rel="stylesheet">
    <style>
        body {
            margin: 0;
            padding: 0;
        }
    </style>
</head>
<body>
    <redoc spec-url='/swagger/doc.json'></redoc>
    <script src="https://cdn.jsdelivr.net/npm/redoc/bundles/redoc.standalone.js"></script>
</body>
</html>`, config.Title)
}

// APIDocumentation API文档中间件
func APIDocumentation(config SwaggerConfig) gin.HandlerFunc {
	doc := NewAPIDoc(config)

	// 自动发现和注册路由
	// 这里可以通过反射或其他方式自动发现路由
	// 为了示例，手动添加一些路由
	doc.AddRoute(RouteInfo{
		Method:      "POST",
		Path:        "/api/v1/auth/login",
		Summary:     "用户登录",
		Description: "使用用户名和密码进行身份验证",
		Tags:        []string{"认证"},
		Parameters: []Parameter{
			{
				Name:        "body",
				In:          "body",
				Description: "登录请求",
				Required:    true,
				Schema: &Schema{
					Type: "object",
					Properties: map[string]*Schema{
						"username": {Type: "string", Example: "admin"},
						"password": {Type: "string", Example: "password123"},
					},
					Required: []string{"username", "password"},
				},
			},
		},
		Responses: map[string]Response{
			"200": {
				Description: "登录成功",
				Schema: &Schema{
					Ref: "#/definitions/Response",
				},
			},
			"401": {
				Description: "认证失败",
				Schema: &Schema{
					Ref: "#/definitions/ErrorResponse",
				},
			},
		},
	})

	return SwaggerUI(config, doc)
}

// GetAPISpec 获取API规范
func GetAPISpec(config SwaggerConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		doc := NewAPIDoc(config)
		spec := doc.GenerateSpec()

		response.Success(c, spec, "API specification retrieved successfully")
	}
}