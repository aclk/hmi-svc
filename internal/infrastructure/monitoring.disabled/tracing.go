package monitoring

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/jaeger"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// TracingConfig 追踪配置
type TracingConfig struct {
	Enabled     bool   `yaml:"enabled"`
	ServiceName string `yaml:"service_name"`
	Environment string `yaml:"environment"`
	Version     string `yaml:"version"`

	// Jaeger配置
	Jaeger JaegerConfig `yaml:"jaeger"`

	// Zipkin配置
	Zipkin ZipkinConfig `yaml:"zipkin"`

	// OTLP配置
	OTLP OTLPConfig `yaml:"otlp"`

	// 采样配置
	Sampling struct {
		Type  string  `yaml:"type"`  // always, never, traceidratio
		Ratio float64 `yaml:"ratio"` // 采样率 (0-1)
	} `yaml:"sampling"`
}

// JaegerConfig Jaeger配置
type JaegerConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Endpoint  string `yaml:"endpoint"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
	AgentHost string `yaml:"agent_host"`
	AgentPort string `yaml:"agent_port"`
}

// ZipkinConfig Zipkin配置
type ZipkinConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Endpoint string `yaml:"endpoint"`
}

// OTLPConfig OTLP配置
type OTLPConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Endpoint   string `yaml:"endpoint"`
	Headers    map[string]string `yaml:"headers"`
	Insecure   bool   `yaml:"insecure"`
	TLSCertFile string `yaml:"tls_cert_file"`
	TLSKeyFile  string `yaml:"tls_key_file"`
}

// Tracer 追踪器
type Tracer struct {
	provider trace.TracerProvider
	tracer   trace.Tracer
	config   *TracingConfig
}

// NewTracer 创建追踪器
func NewTracer(config *TracingConfig) (*Tracer, error) {
	if config == nil {
		config = &TracingConfig{
			Enabled:     true,
			ServiceName: "vlm-hmi",
			Environment: "production",
			Version:     "1.0.0",
		}
	}

	tracer := &Tracer{
		config: config,
	}

	if config.Enabled {
		if err := tracer.initProvider(); err != nil {
			return nil, fmt.Errorf("failed to initialize tracer provider: %w", err)
		}
		tracer.tracer = otel.Tracer(config.ServiceName)
	}

	return tracer, nil
}

// initProvider 初始化追踪提供者
func (t *Tracer) initProvider() error {
	var exporter sdktrace.SpanExporter
	var err error

	// 选择导出器
	if t.config.Jaeger.Enabled {
		if t.config.Jaeger.Endpoint != "" {
			// 使用Collector
			exporter, err = jaeger.New(jaeger.WithCollectorEndpoint(
				jaeger.WithEndpoint(t.config.Jaeger.Endpoint),
				jaeger.WithUsername(t.config.Jaeger.Username),
				jaeger.WithPassword(t.config.Jaeger.Password),
			))
		} else {
			// 使用Agent
			exporter, err = jaeger.New(jaeger.WithAgentEndpoint(
				jaeger.WithAgentHost(t.config.Jaeger.AgentHost),
				jaeger.WithAgentPort(t.config.Jaeger.AgentPort),
			))
		}
	} else if t.config.Zipkin.Enabled {
		exporter, err = zipkin.New(t.config.Zipkin.Endpoint)
	} else if t.config.OTLP.Enabled {
		opts := []otlptracehttp.Option{
			otlptracehttp.WithEndpoint(t.config.OTLP.Endpoint),
			otlptracehttp.WithHeaders(t.config.OTLP.Headers),
		}

		if t.config.OTLP.Insecure {
			opts = append(opts, otlptracehttp.WithInsecure())
		}

		exporter, err = otlptracehttp.New(context.Background(), opts...)
	} else {
		// 默认使用Jaeger
		exporter, err = jaeger.New(jaeger.WithAgentEndpoint())
	}

	if err != nil {
		return fmt.Errorf("failed to create trace exporter: %w", err)
	}

	// 创建采样器
	var sampler sdktrace.Sampler
	switch t.config.Sampling.Type {
	case "always":
		sampler = sdktrace.AlwaysSample()
	case "never":
		sampler = sdktrace.NeverSample()
	case "traceidratio":
		sampler = sdktrace.TraceIDRatioBased(t.config.Sampling.Ratio)
	default:
		sampler = sdktrace.AlwaysSample()
	}

	// 创建资源
	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(t.config.ServiceName),
			semconv.ServiceVersionKey.String(t.config.Version),
			semconv.DeploymentEnvironmentKey.String(t.config.Environment),
		),
	)
	if err != nil {
		return fmt.Errorf("failed to create resource: %w", err)
	}

	// 创建追踪提供者
	t.provider = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithSampler(sampler),
		sdktrace.WithResource(res),
	)

	// 设置全局追踪提供者
	otel.SetTracerProvider(t.provider)

	// 设置全局传播器
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
		propagation.Jaeger{},
	))

	return nil
}

// StartSpan 开始Span
func (t *Tracer) StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	if !t.config.Enabled {
		return ctx, trace.SpanFromContext(ctx)
	}

	return t.tracer.Start(ctx, name, opts...)
}

// AddSpanAttributes 添加Span属性
func (t *Tracer) AddSpanAttributes(ctx context.Context, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if !t.config.Enabled || !span.IsRecording() {
		return
	}

	span.SetAttributes(attrs...)
}

// AddSpanEvent 添加Span事件
func (t *Tracer) AddSpanEvent(ctx context.Context, name string, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if !t.config.Enabled || !span.IsRecording() {
		return
	}

	span.AddEvent(name, trace.WithAttributes(attrs...))
}

// SetSpanStatus 设置Span状态
func (t *Tracer) SetSpanStatus(ctx context.Context, code codes.Code, message string) {
	span := trace.SpanFromContext(ctx)
	if !t.config.Enabled || !span.IsRecording() {
		return
	}

	span.SetStatus(code, message)
}

// RecordError 记录错误
func (t *Tracer) RecordError(ctx context.Context, err error, opts ...trace.EventOption) {
	span := trace.SpanFromContext(ctx)
	if !t.config.Enabled || !span.IsRecording() {
		return
	}

	span.RecordError(err, opts...)
}

// GetTraceID 获取追踪ID
func (t *Tracer) GetTraceID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if !t.config.Enabled {
		return ""
	}

	return span.SpanContext().TraceID().String()
}

// GetSpanID 获取Span ID
func (t *Tracer) GetSpanID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if !t.config.Enabled {
		return ""
	}

	return span.SpanContext().SpanID().String()
}

// Shutdown 关闭追踪器
func (t *Tracer) Shutdown(ctx context.Context) error {
	if t.provider != nil {
		return t.provider.Shutdown(ctx)
	}
	return nil
}

// TracingMiddleware 追踪中间件
type TracingMiddleware struct {
	tracer *Tracer
}

// NewTracingMiddleware 创建追踪中间件
func NewTracingMiddleware(tracer *Tracer) *TracingMiddleware {
	return &TracingMiddleware{
		tracer: tracer,
	}
}

// Middleware 返回Gin中间件
func (tm *TracingMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !tm.tracer.config.Enabled {
			c.Next()
			return
		}

		// 从请求头提取追踪上下文
		ctx := otel.GetTextMapPropagator().Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))

		// 创建Span
		spanName := fmt.Sprintf("%s %s", c.Request.Method, c.FullPath())
		ctx, span := tm.tracer.StartSpan(ctx, spanName,
			trace.WithAttributes(
				attribute.String("http.method", c.Request.Method),
				attribute.String("http.url", c.Request.URL.String()),
				attribute.String("http.host", c.Request.Host),
				attribute.String("http.user_agent", c.Request.UserAgent()),
				attribute.String("http.remote_addr", c.Request.RemoteAddr),
				attribute.String("http.proto", c.Request.Proto),
			),
		)
		defer span.End()

		// 更新请求上下文
		c.Request = c.Request.WithContext(ctx)

		// 继续处理请求
		c.Next()

		// 设置响应状态
		statusCode := c.Writer.Status()
		span.SetAttributes(
			attribute.Int("http.status_code", statusCode),
			attribute.Int("http.response_size", c.Writer.Size()),
		)

		// 根据状态码设置Span状态
		if statusCode >= 400 && statusCode < 500 {
			tm.tracer.SetSpanStatus(c.Request.Context(), codes.Error, fmt.Sprintf("Client error: %d", statusCode))
		} else if statusCode >= 500 {
			tm.tracer.SetSpanStatus(c.Request.Context(), codes.Error, fmt.Sprintf("Server error: %d", statusCode))
		} else {
			tm.tracer.SetSpanStatus(c.Request.Context(), codes.Ok, "Success")
		}
	}
}

// TraceContext 追踪上下文
type TraceContext struct {
	TraceID string `json:"trace_id"`
	SpanID  string `json:"span_id"`
}

// ExtractTraceContext 提取追踪上下文
func (tm *TracingMiddleware) ExtractTraceContext(c *gin.Context) TraceContext {
	ctx := c.Request.Context()
	return TraceContext{
		TraceID: tm.tracer.GetTraceID(ctx),
		SpanID:  tm.tracer.GetSpanID(ctx),
	}
}

// TracerFactory 追踪器工厂
type TracerFactory struct {
	tracers map[string]*Tracer
	mu      sync.RWMutex
}

// NewTracerFactory 创建追踪器工厂
func NewTracerFactory() *TracerFactory {
	return &TracerFactory{
		tracers: make(map[string]*Tracer),
	}
}

// GetTracer 获取追踪器
func (tf *TracerFactory) GetTracer(name string, config *TracingConfig) (*Tracer, error) {
	tf.mu.RLock()
	tracer, exists := tf.tracers[name]
	tf.mu.RUnlock()

	if exists {
		return tracer, nil
	}

	tf.mu.Lock()
	defer tf.mu.Unlock()

	// 双重检查
	if tracer, exists := tf.tracers[name]; exists {
		return tracer, nil
	}

	// 创建新的追踪器
	newTracer, err := NewTracer(config)
	if err != nil {
		return nil, err
	}

	tf.tracers[name] = newTracer
	return newTracer, nil
}

// CloseAll 关闭所有追踪器
func (tf *TracerFactory) CloseAll(ctx context.Context) error {
	tf.mu.Lock()
	defer tf.mu.Unlock()

	var lastErr error
	for _, tracer := range tf.tracers {
		if err := tracer.Shutdown(ctx); err != nil {
			lastErr = err
		}
	}

	tf.tracers = make(map[string]*Tracer)
	return lastErr
}

// SpanBuilder Span构建器
type SpanBuilder struct {
	tracer   *Tracer
	ctx      context.Context
	span     trace.Span
	attrs    []attribute.KeyValue
	events   []SpanEvent
}

// SpanEvent Span事件
type SpanEvent struct {
	Name      string
	Timestamp time.Time
	Attrs     []attribute.KeyValue
}

// NewSpanBuilder 创建Span构建器
func NewSpanBuilder(tracer *Tracer, ctx context.Context, name string) *SpanBuilder {
	return &SpanBuilder{
		tracer: tracer,
		ctx:    ctx,
	}
}

// WithAttributes 添加属性
func (sb *SpanBuilder) WithAttributes(attrs ...attribute.KeyValue) *SpanBuilder {
	sb.attrs = append(sb.attrs, attrs...)
	return sb
}

// WithEvent 添加事件
func (sb *SpanBuilder) WithEvent(name string, attrs ...attribute.KeyValue) *SpanBuilder {
	sb.events = append(sb.events, SpanEvent{
		Name:      name,
		Timestamp: time.Now(),
		Attrs:     attrs,
	})
	return sb
}

// Start 开始Span
func (sb *SpanBuilder) Start() (context.Context, trace.Span) {
	opts := []trace.SpanStartOption{}
	if len(sb.attrs) > 0 {
		opts = append(opts, trace.WithAttributes(sb.attrs...))
	}

	sb.ctx, sb.span = sb.tracer.StartSpan(sb.ctx, sb.ctxName(), opts...)

	// 添加事件
	for _, event := range sb.events {
		sb.span.AddEvent(event.Name, trace.WithTimestamp(event.Timestamp), trace.WithAttributes(event.Attrs...))
	}

	return sb.ctx, sb.span
}

// ctxName 获取上下文名称
func (sb *SpanBuilder) ctxName() string {
	if sb.span != nil {
		return sb.span.Name()
	}
	return "unknown"
}