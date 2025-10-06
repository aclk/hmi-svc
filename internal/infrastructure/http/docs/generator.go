package docs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// AutoDocConfig 自动文档生成配置
type AutoDocConfig struct {
	Enable              bool
	ScanPackages        []string
	OutputPath          string
	IncludePrivate      bool
	GenerateExamples    bool
	ValidateTags        bool
	AutoRegisterRoutes  bool
	IncludeRequestBody  bool
	IncludeResponseBody bool
	ParseComments       bool
}

// DefaultAutoDocConfig 默认自动文档配置
func DefaultAutoDocConfig() AutoDocConfig {
	return AutoDocConfig{
		Enable:              true,
		ScanPackages:        []string{"./internal/infrastructure/http/handlers"},
		OutputPath:          "./docs/api",
		IncludePrivate:      false,
		GenerateExamples:    true,
		ValidateTags:        true,
		AutoRegisterRoutes:  true,
		IncludeRequestBody:  true,
		IncludeResponseBody: true,
		ParseComments:       true,
	}
}

// DocGenerator 文档生成器
type DocGenerator struct {
	config       AutoDocConfig
	swaggerSpec  *SwaggerSpec
	routes       []RouteDoc
	models       map[string]*Schema
	annotations  map[string][]Annotation
}

// RouteDoc 路由文档
type RouteDoc struct {
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	Summary     string            `json:"summary"`
	Description string            `json:"description"`
	Tags        []string          `json:"tags"`
	Parameters  []Parameter       `json:"parameters"`
	Responses   map[string]Response `json:"responses"`
	Examples    map[string]interface{} `json:"examples,omitempty"`
	Security    []map[string][]string `json:"security,omitempty"`
	Deprecated  bool              `json:"deprecated,omitempty"`
	Handler     string            `json:"handler,omitempty"`
}

// Annotation 注解
type Annotation struct {
	Type        string            `json:"type"`
	Value       string            `json:"value"`
	Parameters  map[string]string `json:"parameters"`
	Line        int               `json:"line"`
}

// NewDocGenerator 创建文档生成器
func NewDocGenerator(config AutoDocConfig) *DocGenerator {
	return &DocGenerator{
		config:      config,
		routes:      make([]RouteDoc, 0),
		models:      make(map[string]*Schema),
		annotations: make(map[string][]Annotation),
	}
}

// ScanAndGenerate 扫描并生成文档
func (g *DocGenerator) ScanAndGenerate() error {
	if !g.config.Enable {
		return nil
	}

	// 扫描包
	for _, pkg := range g.config.ScanPackages {
		if err := g.scanPackage(pkg); err != nil {
			return fmt.Errorf("failed to scan package %s: %w", pkg, err)
		}
	}

	// 生成Swagger规范
	g.generateSwaggerSpec()

	return nil
}

// scanPackage 扫描包
func (g *DocGenerator) scanPackage(packagePath string) error {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, packagePath, nil, parser.ParseComments)
	if err != nil {
		return err
	}

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			g.parseFile(fset, file)
		}
	}

	return nil
}

// parseFile 解析文件
func (g *DocGenerator) parseFile(fset *token.FileSet, file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			g.parseFunction(fset, node)
		case *ast.TypeSpec:
			g.parseType(node)
		}
		return true
	})
}

// parseFunction 解析函数
func (g *DocGenerator) parseFunction(fset *token.FileSet, fn *ast.FuncDecl) {
	if fn.Doc == nil {
		return
	}

	// 解析注释中的文档注解
	comments := fn.Doc.Text()
	annotations := g.parseAnnotations(comments)

	// 检查是否是API处理器函数
	if !g.isAPIHandler(fn, annotations) {
		return
	}

	// 生成路由文档
	route := g.generateRouteDoc(fn, annotations)
	if route != nil {
		g.routes = append(g.routes, *route)
	}
}

// parseType 解析类型
func (g *DocGenerator) parseType(typeSpec *ast.TypeSpec) {
	if structType, ok := typeSpec.Type.(*ast.StructType); ok {
		schema := g.generateSchemaFromStruct(typeSpec.Name.Name, structType)
		if schema != nil {
			g.models[typeSpec.Name.Name] = schema
		}
	}
}

// parseAnnotations 解析注解
func (g *DocGenerator) parseAnnotations(comments string) []Annotation {
	var annotations []Annotation
	lines := strings.Split(comments, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "@") {
			annotation := g.parseAnnotation(line, i+1)
			if annotation != nil {
				annotations = append(annotations, *annotation)
			}
		}
	}

	return annotations
}

// parseAnnotation 解析单个注解
func (g *DocGenerator) parseAnnotation(line string, lineNum int) *Annotation {
	// 匹配注解格式: @Type value param1=value1 param2=value2
	re := regexp.MustCompile(`@(\w+)\s+([^@]*?)(?:\s+(\w+)=([^@\s]+))*`)
	matches := re.FindStringSubmatch(line)

	if len(matches) < 3 {
		return nil
	}

	annotation := &Annotation{
		Type:       matches[1],
		Value:      strings.TrimSpace(matches[2]),
		Parameters: make(map[string]string),
		Line:       lineNum,
	}

	// 解析参数
	paramRe := regexp.MustCompile(`(\w+)=([^@\s]+)`)
	paramMatches := paramRe.FindAllStringSubmatch(line, -1)
	for _, match := range paramMatches {
		if len(match) == 3 {
			annotation.Parameters[match[1]] = match[2]
		}
	}

	return annotation
}

// isAPIHandler 检查是否是API处理器
func (g *DocGenerator) isAPIHandler(fn *ast.FuncDecl, annotations []Annotation) bool {
	// 检查函数签名
	if fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}

	// 检查参数类型是否是 *gin.Context
	param := fn.Type.Params.List[0]
	if starExpr, ok := param.Type.(*ast.StarExpr); ok {
		if selectorExpr, ok := starExpr.X.(*ast.SelectorExpr); ok {
			if ident, ok := selectorExpr.X.(*ast.Ident); ok {
				return ident.Name == "gin" && selectorExpr.Sel.Name == "Context"
			}
		}
	}

	return false
}

// generateRouteDoc 生成路由文档
func (g *DocGenerator) generateRouteDoc(fn *ast.FuncDecl, annotations []Annotation) *RouteDoc {
	route := &RouteDoc{
		Parameters: make([]Parameter, 0),
		Responses:  make(map[string]Response),
		Examples:   make(map[string]interface{}),
	}

	// 从注解提取信息
	for _, annotation := range annotations {
		switch annotation.Type {
		case "Summary":
			route.Summary = annotation.Value
		case "Description":
			route.Description = annotation.Value
		case "Tags":
			route.Tags = strings.Split(annotation.Value, ",")
			for i, tag := range route.Tags {
				route.Tags[i] = strings.TrimSpace(tag)
			}
		case "Router":
			parts := strings.Fields(annotation.Value)
			if len(parts) >= 2 {
				route.Path = parts[0]
				route.Method = strings.ToUpper(parts[1])
			}
		case "Param":
			param := g.parseParameterAnnotation(annotation)
			if param != nil {
				route.Parameters = append(route.Parameters, *param)
			}
		case "Success":
			response := g.parseResponseAnnotation(annotation)
			if response != nil {
				code := annotation.Parameters["code"]
				if code == "" {
					code = "200"
				}
				route.Responses[code] = *response
			}
		case "Failure":
			response := g.parseResponseAnnotation(annotation)
			if response != nil {
				code := annotation.Parameters["code"]
				if code == "" {
					code = "400"
				}
				route.Responses[code] = *response
			}
		case "Security":
			// 解析安全要求
			if route.Security == nil {
				route.Security = make([]map[string][]string, 0)
			}
			security := map[string][]string{
				annotation.Value: []string{},
			}
			route.Security = append(route.Security, security)
		case "Deprecated":
			route.Deprecated = true
		}
	}

	// 设置默认值
	if route.Method == "" || route.Path == "" {
		return nil
	}

	if route.Summary == "" {
		route.Summary = fn.Name.Name
	}

	// 生成示例
	if g.config.GenerateExamples {
		g.generateExamples(route)
	}

	return route
}

// parseParameterAnnotation 解析参数注解
func (g *DocGenerator) parseParameterAnnotation(annotation Annotation) *Parameter {
	param := &Parameter{
		Name:        annotation.Value,
		Description: annotation.Parameters["desc"],
		Required:    annotation.Parameters["required"] == "true",
		Type:        annotation.Parameters["type"],
		Format:      annotation.Parameters["format"],
		In:          annotation.Parameters["in"],
	}

	// 设置默认值
	if param.In == "" {
		param.In = "query"
	}
	if param.Type == "" {
		param.Type = "string"
	}

	// 解析枚举值
	if enumStr := annotation.Parameters["enum"]; enumStr != "" {
		param.Enum = strings.Split(enumStr, ",")
		for i, e := range param.Enum {
			param.Enum[i] = strings.TrimSpace(e)
		}
	}

	// 解析示例
	if example := annotation.Parameters["example"]; example != "" {
		param.Example = example
	}

	return param
}

// parseResponseAnnotation 解析响应注解
func (g *DocGenerator) parseResponseAnnotation(annotation Annotation) *Response {
	response := &Response{
		Description: annotation.Value,
	}

	// 解析响应模式
	if schemaType := annotation.Parameters["type"]; schemaType != "" {
		response.Schema = &Schema{
			Type: schemaType,
		}

		// 如果是对象引用
		if ref := annotation.Parameters["ref"]; ref != "" {
			response.Schema.Ref = "#/definitions/" + ref
		}
	}

	return response
}

// generateSchemaFromStruct 从结构体生成模式
func (g *DocGenerator) generateSchemaFromStruct(name string, structType *ast.StructType) *Schema {
	schema := &Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
		Required:   make([]string, 0),
	}

	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 {
			continue
		}

		fieldName := field.Names[0].Name

		// 跳过私有字段
		if !g.config.IncludePrivate && !ast.IsExported(fieldName) {
			continue
		}

		fieldSchema := g.generateFieldSchema(field)
		if fieldSchema != nil {
			// 从JSON标签获取字段名
			jsonName := g.getJSONFieldName(field.Tag)
			if jsonName == "" {
				jsonName = strings.ToLower(fieldName)
			}

			schema.Properties[jsonName] = fieldSchema

			// 检查是否必需
			if g.isRequiredField(field.Tag) {
				schema.Required = append(schema.Required, jsonName)
			}
		}
	}

	return schema
}

// generateFieldSchema 生成字段模式
func (g *DocGenerator) generateFieldSchema(field *ast.Field) *Schema {
	schema := &Schema{}

	// 解析字段类型
	switch fieldType := field.Type.(type) {
	case *ast.Ident:
		schema.Type = g.mapGoTypeToSwagger(fieldType.Name)
	case *ast.ArrayType:
		schema.Type = "array"
		schema.Items = &Schema{
			Type: g.mapGoTypeToSwagger(g.getTypeString(fieldType.Elt)),
		}
	case *ast.StarExpr:
		// 指针类型
		schema = g.generateFieldSchema(&ast.Field{Type: fieldType.X})
	case *ast.MapType:
		schema.Type = "object"
		schema.AdditionalProperties = true
	}

	// 从标签解析验证信息
	if field.Tag != nil {
		g.parseFieldTags(field.Tag, schema)
	}

	return schema
}

// mapGoTypeToSwagger 映射Go类型到Swagger类型
func (g *DocGenerator) mapGoTypeToSwagger(goType string) string {
	typeMap := map[string]string{
		"bool":    "boolean",
		"int":     "integer",
		"int8":    "integer",
		"int16":   "integer",
		"int32":   "integer",
		"int64":   "integer",
		"uint":    "integer",
		"uint8":   "integer",
		"uint16":  "integer",
		"uint32":  "integer",
		"uint64":  "integer",
		"float32": "number",
		"float64": "number",
		"string":  "string",
		"byte":    "string",
		"rune":    "string",
		"Time":    "string",
	}

	if swaggerType, exists := typeMap[goType]; exists {
		return swaggerType
	}

	return "string" // 默认类型
}

// getTypeString 获取类型字符串
func (g *DocGenerator) getTypeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.StarExpr:
		return g.getTypeString(t.X)
	}
	return "interface{}"
}

// getJSONFieldName 从标签获取JSON字段名
func (g *DocGenerator) getJSONFieldName(tag *ast.BasicLit) string {
	if tag == nil {
		return ""
	}

	tagValue := strings.Trim(tag.Value, "`")
	re := regexp.MustCompile(`json:"([^"]+)"`)
	matches := re.FindStringSubmatch(tagValue)

	if len(matches) > 1 {
		jsonTag := matches[1]
		parts := strings.Split(jsonTag, ",")
		if len(parts) > 0 && parts[0] != "-" {
			return parts[0]
		}
	}

	return ""
}

// isRequiredField 检查字段是否必需
func (g *DocGenerator) isRequiredField(tag *ast.BasicLit) bool {
	if tag == nil {
		return false
	}

	tagValue := strings.Trim(tag.Value, "`")
	return strings.Contains(tagValue, "binding:\"required") ||
		   strings.Contains(tagValue, `validate:"required`)
}

// parseFieldTags 解析字段标签
func (g *DocGenerator) parseFieldTags(tag *ast.BasicLit, schema *Schema) {
	if tag == nil {
		return
	}

	tagValue := strings.Trim(tag.Value, "`")

	// 解析验证标签
	if bindingRe := regexp.MustCompile(`binding:"([^"]+)"`); bindingRe.MatchString(tagValue) {
		matches := bindingRe.FindStringSubmatch(tagValue)
		if len(matches) > 1 {
			g.parseValidationRules(matches[1], schema)
		}
	}

	// 解析示例
	if exampleRe := regexp.MustCompile(`example:"([^"]+)"`); exampleRe.MatchString(tagValue) {
		matches := exampleRe.FindStringSubmatch(tagValue)
		if len(matches) > 1 {
			schema.Example = matches[1]
		}
	}

	// 解析描述
	if descRe := regexp.MustCompile(`description:"([^"]+)"`); descRe.MatchString(tagValue) {
		matches := descRe.FindStringSubmatch(tagValue)
		if len(matches) > 1 {
			schema.Description = matches[1]
		}
	}
}

// parseValidationRules 解析验证规则
func (g *DocGenerator) parseValidationRules(rules string, schema *Schema) {
	parts := strings.Split(rules, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)

		if strings.HasPrefix(part, "min=") {
			if min, err := strconv.Atoi(part[4:]); err == nil {
				minVal := float64(min)
				schema.Minimum = &minVal
			}
		} else if strings.HasPrefix(part, "max=") {
			if max, err := strconv.Atoi(part[4:]); err == nil {
				maxVal := float64(max)
				schema.Maximum = &maxVal
			}
		} else if strings.HasPrefix(part, "oneof=") {
			enumStr := part[6:]
			enumValues := strings.Split(enumStr, " ")
			schema.Enum = make([]interface{}, len(enumValues))
			for i, v := range enumValues {
				schema.Enum[i] = v
			}
		} else if part == "email" {
			schema.Format = "email"
		} else if part == "url" {
			schema.Format = "uri"
		} else if part == "uuid" {
			schema.Format = "uuid"
		}
	}
}

// generateExamples 生成示例
func (g *DocGenerator) generateExamples(route *RouteDoc) {
	// 生成请求示例
	if g.config.IncludeRequestBody {
		for _, param := range route.Parameters {
			if param.In == "body" && param.Schema != nil {
				example := g.generateSchemaExample(param.Schema)
				if example != nil {
					route.Examples["request"] = example
				}
			}
		}
	}

	// 生成响应示例
	if g.config.IncludeResponseBody {
		for code, resp := range route.Responses {
			if resp.Schema != nil {
				example := g.generateSchemaExample(resp.Schema)
				if example != nil {
					route.Examples["response_"+code] = example
				}
			}
		}
	}
}

// generateSchemaExample 生成模式示例
func (g *DocGenerator) generateSchemaExample(schema *Schema) interface{} {
	if schema.Example != nil {
		return schema.Example
	}

	switch schema.Type {
	case "object":
		if schema.Properties != nil {
			example := make(map[string]interface{})
			for name, prop := range schema.Properties {
				example[name] = g.generateSchemaExample(prop)
			}
			return example
		}
		return map[string]interface{}{}

	case "array":
		if schema.Items != nil {
			itemExample := g.generateSchemaExample(schema.Items)
			return []interface{}{itemExample}
		}
		return []interface{}{}

	case "string":
		if schema.Format == "date-time" {
			return time.Now().Format(time.RFC3339)
		} else if schema.Format == "email" {
			return "user@example.com"
		} else if schema.Format == "uuid" {
			return "123e4567-e89b-12d3-a456-426614174000"
		}
		return "string"

	case "integer":
		return 42

	case "number":
		return 3.14

	case "boolean":
		return true

	default:
		return nil
	}
}

// generateSwaggerSpec 生成Swagger规范
func (g *DocGenerator) generateSwaggerSpec() {
	config := DefaultSwaggerConfig()
	doc := NewAPIDoc(config)

	// 添加路由
	for _, route := range g.routes {
		routeInfo := RouteInfo{
			Method:      route.Method,
			Path:        route.Path,
			Summary:     route.Summary,
			Description: route.Description,
			Tags:        route.Tags,
			Parameters:  route.Parameters,
			Responses:   route.Responses,
			Security:    route.Security,
			Deprecated:  route.Deprecated,
		}
		doc.AddRoute(routeInfo)
	}

	// 添加模型定义
	for name, schema := range g.models {
		doc.spec.Definitions[name] = Definition{
			Type:       schema.Type,
			Properties: schema.Properties,
			Required:   schema.Required,
		}
	}

	g.swaggerSpec = doc.GenerateSpec()
}

// GetSwaggerSpec 获取Swagger规范
func (g *DocGenerator) GetSwaggerSpec() *SwaggerSpec {
	return g.swaggerSpec
}

// AutoGenerateAPI 自动生成API文档中间件
func AutoGenerateAPI(config AutoDocConfig) gin.HandlerFunc {
	generator := NewDocGenerator(config)

	// 在应用启动时扫描并生成文档
	if err := generator.ScanAndGenerate(); err != nil {
		fmt.Printf("Failed to generate API documentation: %v\n", err)
	}

	return func(c *gin.Context) {
		if c.Request.URL.Path == "/docs/api.json" {
			spec := generator.GetSwaggerSpec()
			if spec != nil {
				response.NewBuilder(c).
				Data(spec).
				Message("API documentation generated successfully").
				OK()
			} else {
				response.InternalError(c, "Failed to generate API documentation")
			}
			return
		}

		c.Next()
	}
}