package container

import (
	"context"
	"fmt"
	"sync"

	"go-backend/internal/shared/types"
)

// Container 服务容器
type Container struct {
	services map[string]interface{}
	mu       sync.RWMutex
}

// NewContainer 创建新的服务容器
func NewContainer() *Container {
	return &Container{
		services: make(map[string]interface{}),
	}
}

// Register 注册服务
func (c *Container) Register(name string, service interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.services[name]; exists {
		return fmt.Errorf("service %s already registered", name)
	}

	c.services[name] = service
	return nil
}

// RegisterSingleton 注册单例服务
func (c *Container) RegisterSingleton(name string, factory func() interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.services[name]; exists {
		return fmt.Errorf("service %s already registered", name)
	}

	// 创建懒加载的单例
	var once sync.Once
	var instance interface{}

	c.services[name] = func() interface{} {
		once.Do(func() {
			instance = factory()
		})
		return instance
	}

	return nil
}

// Get 获取服务
func (c *Container) Get(name string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	service, exists := c.services[name]
	if !exists {
		return nil, fmt.Errorf("service %s not found", name)
	}

	// 如果是工厂函数，调用它
	if factory, ok := service.(func() interface{}); ok {
		return factory(), nil
	}

	return service, nil
}

// MustGet 获取服务（如果不存在则panic）
func (c *Container) MustGet(name string) interface{} {
	service, err := c.Get(name)
	if err != nil {
		panic(err)
	}
	return service
}

// Has 检查服务是否存在
func (c *Container) Has(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, exists := c.services[name]
	return exists
}

// Unregister 注销服务
func (c *Container) Unregister(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.services, name)
}

// Clear 清空所有服务
func (c *Container) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.services = make(map[string]interface{})
}

// Services 获取所有服务名称
func (c *Container) Services() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var names []string
	for name := range c.services {
		names = append(names, name)
	}
	return names
}

// Health 健康检查
func (c *Container) Health(ctx context.Context) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for name, service := range c.services {
		// 如果是工厂函数，先调用获取实例
		if factory, ok := service.(func() interface{}); ok {
			service = factory()
		}

		// 检查服务是否实现了健康检查接口
		if healthChecker, ok := service.(types.Service); ok {
			if err := healthChecker.Health(ctx); err != nil {
				return fmt.Errorf("service %s health check failed: %w", name, err)
			}
		}
	}

	return nil
}

// 便捷的类型安全访问方法

// GetDatabase 获取数据库服务
func (c *Container) GetDatabase() (types.Database, error) {
	service, err := c.Get("database")
	if err != nil {
		return nil, err
	}

	db, ok := service.(types.Database)
	if !ok {
		return nil, fmt.Errorf("database service is not of type Database")
	}

	return db, nil
}

// GetCache 获取缓存服务
func (c *Container) GetCache() (types.Cache, error) {
	service, err := c.Get("cache")
	if err != nil {
		return nil, err
	}

	cache, ok := service.(types.Cache)
	if !ok {
		return nil, fmt.Errorf("cache service is not of type Cache")
	}

	return cache, nil
}

// GetLogger 获取日志服务
func (c *Container) GetLogger() (types.Logger, error) {
	service, err := c.Get("logger")
	if err != nil {
		return nil, err
	}

	logger, ok := service.(types.Logger)
	if !ok {
		return nil, fmt.Errorf("logger service is not of type Logger")
	}

	return logger, nil
}

// GetConfig 获取配置服务
func (c *Container) GetConfig() (types.Config, error) {
	service, err := c.Get("config")
	if err != nil {
		return nil, err
	}

	config, ok := service.(types.Config)
	if !ok {
		return nil, fmt.Errorf("config service is not of type Config")
	}

	return config, nil
}

// GetAuthService 获取认证服务
func (c *Container) GetAuthService() (types.AuthService, error) {
	service, err := c.Get("auth_service")
	if err != nil {
		return nil, err
	}

	authService, ok := service.(types.AuthService)
	if !ok {
		return nil, fmt.Errorf("auth_service is not of type AuthService")
	}

	return authService, nil
}

// GetValidatorService 获取验证服务
func (c *Container) GetValidatorService() (types.ValidatorService, error) {
	service, err := c.Get("validator_service")
	if err != nil {
		return nil, err
	}

	validator, ok := service.(types.ValidatorService)
	if !ok {
		return nil, fmt.Errorf("validator_service is not of type ValidatorService")
	}

	return validator, nil
}

// ServiceRegistry 服务注册表
type ServiceRegistry struct {
	container *Container
	handlers  []types.Handler
}

// NewServiceRegistry 创建新的服务注册表
func NewServiceRegistry(container *Container) *ServiceRegistry {
	return &ServiceRegistry{
		container: container,
		handlers:  make([]types.Handler, 0),
	}
}

// RegisterHandler 注册处理器
func (r *ServiceRegistry) RegisterHandler(handler types.Handler) {
	r.handlers = append(r.handlers, handler)
}

// GetHandlers 获取所有处理器
func (r *ServiceRegistry) GetHandlers() []types.Handler {
	return r.handlers
}

// RegisterService 注册服务
func (r *ServiceRegistry) RegisterService(name string, service interface{}) error {
	return r.container.Register(name, service)
}

// RegisterSingletonService 注册单例服务
func (r *ServiceRegistry) RegisterSingletonService(name string, factory func() interface{}) error {
	return r.container.RegisterSingleton(name, factory)
}

// Bootstrap 引导程序，用于初始化所有服务
func (r *ServiceRegistry) Bootstrap(ctx context.Context) error {
	// 可以在这里执行服务初始化逻辑
	// 例如：运行数据库迁移、预热缓存等

	// 执行健康检查
	if err := r.container.Health(ctx); err != nil {
		return fmt.Errorf("service health check failed: %w", err)
	}

	return nil
}

// Shutdown 关闭所有服务
func (r *ServiceRegistry) Shutdown(ctx context.Context) error {
	// 执行优雅关闭逻辑
	// 例如：关闭数据库连接、保存缓存等

	// 关闭数据库连接
	if db, err := r.container.GetDatabase(); err == nil {
		if closer, ok := db.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				return fmt.Errorf("failed to close database: %w", err)
			}
		}
	}

	return nil
}

// 全局容器实例
var (
	globalContainer     *Container
	globalRegistry      *ServiceRegistry
	globalContainerOnce sync.Once
)

// GlobalContainer 获取全局容器实例
func GlobalContainer() *Container {
	globalContainerOnce.Do(func() {
		globalContainer = NewContainer()
		globalRegistry = NewServiceRegistry(globalContainer)
	})
	return globalContainer
}

// GlobalRegistry 获取全局注册表实例
func GlobalRegistry() *ServiceRegistry {
	GlobalContainer() // 确保容器已初始化
	return globalRegistry
}

// 便捷的全局访问函数

// MustGetDatabase 获取数据库服务（全局）
func MustGetDatabase() types.Database {
	db, err := GlobalContainer().GetDatabase()
	if err != nil {
		panic(err)
	}
	return db
}

// MustGetLogger 获取日志服务（全局）
func MustGetLogger() types.Logger {
	logger, err := GlobalContainer().GetLogger()
	if err != nil {
		panic(err)
	}
	return logger
}

// MustGetConfig 获取配置服务（全局）
func MustGetConfig() types.Config {
	config, err := GlobalContainer().GetConfig()
	if err != nil {
		panic(err)
	}
	return config
}

// MustGetAuthService 获取认证服务（全局）
func MustGetAuthService() types.AuthService {
	authService, err := GlobalContainer().GetAuthService()
	if err != nil {
		panic(err)
	}
	return authService
}