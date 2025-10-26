package main

import (
	"context"

	"go-backend/internal/application/services"
	authrepository "go-backend/internal/domain/auth/repository"
	corerepository "go-backend/internal/domain/core/repository"
	plcrepository "go-backend/internal/domain/plc/repository"
	warehouserepository "go-backend/internal/domain/warehouse/repository"
	warehouseservice "go-backend/internal/domain/warehouse/service"
	wmsrepository "go-backend/internal/domain/wms/repository"
	dbrepo "go-backend/internal/infrastructure/database/repositories"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
	gormrepo "go-backend/internal/infrastructure/persistence/gorm"
	"go-backend/internal/shared/types"
	"gorm.io/gorm"
)

// ProvideUserRepository 提供用户仓储
func ProvideUserRepository(db *gorm.DB) corerepository.UserRepository {
	return gormrepo.NewUserRepository(db)
}

// ProvideUserSessionRepository 提供会话仓储
func ProvideUserSessionRepository(db *gorm.DB) corerepository.UserSessionRepository {
	return gormrepo.NewUserSessionRepository(db)
}

// ProvideUserTrayPermissionRepository 提供托盘权限仓储
func ProvideUserTrayPermissionRepository(db *gorm.DB) corerepository.UserTrayPermissionRepository {
	return gormrepo.NewUserTrayPermissionRepository(db)
}

// ProvideSystemSettingRepository 提供系统配置仓储
func ProvideSystemSettingRepository(db *gorm.DB) corerepository.SystemSettingRepository {
	return gormrepo.NewSystemSettingRepository(db)
}

// ProvideOperationLogRepository 提供操作日志仓储
func ProvideOperationLogRepository(db *gorm.DB) corerepository.OperationLogRepository {
	return gormrepo.NewOperationLogRepository(db)
}

// ProvideDictionaryRepository 提供数据字典仓储
func ProvideDictionaryRepository(db *gorm.DB) corerepository.DictionaryRepository {
	return gormrepo.NewDictionaryRepository(db)
}

// ProvideDictionaryItemRepository 提供字典项仓储
func ProvideDictionaryItemRepository(db *gorm.DB) corerepository.DictionaryItemRepository {
	return gormrepo.NewDictionaryItemRepository(db)
}

// ProvideHostInstructionRepository 提供指令仓储
func ProvideHostInstructionRepository(db *gorm.DB) wmsrepository.HostInstructionRepository {
	return gormrepo.NewHostInstructionRepository(db)
}

// ProvideWMSItemRepository 提供物料仓储
func ProvideWMSItemRepository(db *gorm.DB) wmsrepository.WMSItemRepository {
	return gormrepo.NewWMSItemRepository(db)
}

// ProvideGridRepository 提供库位仓储
func ProvideGridRepository(db *gorm.DB) warehouserepository.GridRepository {
	return gormrepo.NewGridRepository(db)
}

// ProvideInventoryRepository 提供库存仓储
func ProvideInventoryRepository(db *gorm.DB) warehouserepository.InventoryRepository {
	return gormrepo.NewInventoryRepository(db)
}

// ProvidePLCTagRepository 提供PLC标签仓储
func ProvidePLCTagRepository(db *gorm.DB) plcrepository.PLCTagRepository {
	return gormrepo.NewPLCTagRepository(db)
}

// ProvideSystemAlarmRepository 提供系统告警仓储
func ProvideSystemAlarmRepository(db *gorm.DB) plcrepository.SystemAlarmRepository {
	return gormrepo.NewSystemAlarmRepository(db)
}

// ProvidePLCTaskRepository 提供PLC任务仓储
func ProvidePLCTaskRepository(db *gorm.DB) warehouserepository.PLCTaskRepository {
	return gormrepo.NewPLCTaskRepository(db)
}

// LoggerAdapter 适配器：将types.Logger适配为logging.Logger
type LoggerAdapter struct {
	logger types.Logger
}

func (l *LoggerAdapter) Debug(ctx context.Context, msg string, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	l.logger.Debug(allFields...)
}

func (l *LoggerAdapter) Info(ctx context.Context, msg string, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	l.logger.Info(allFields...)
}

func (l *LoggerAdapter) Warn(ctx context.Context, msg string, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	l.logger.Warn(allFields...)
}

func (l *LoggerAdapter) Error(ctx context.Context, msg string, err error, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	if err != nil {
		allFields = append(allFields, "error", err)
	}
	l.logger.Error(allFields...)
}

func (l *LoggerAdapter) Fatal(ctx context.Context, msg string, err error, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	if err != nil {
		allFields = append(allFields, "error", err)
	}
	l.logger.Fatal(allFields...)
}

func (l *LoggerAdapter) WithFields(fields map[string]interface{}) logging.Logger {
	return &LoggerAdapter{logger: l.logger.WithFields(fields)}
}

func (l *LoggerAdapter) WithContext(ctx context.Context) logging.Logger {
	return l // types.Logger不支持WithContext
}

// ProvideLoggingLogger 提供logging.Logger接口
func ProvideLoggingLogger(logger types.Logger) logging.Logger {
	return &LoggerAdapter{logger: logger}
}

// EventsLoggerAdapter 适配器：将types.Logger适配为events.Logger
type EventsLoggerAdapter struct {
	logger types.Logger
}

func (l *EventsLoggerAdapter) Debug(ctx context.Context, msg string, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	l.logger.Debug(allFields...)
}

func (l *EventsLoggerAdapter) Info(ctx context.Context, msg string, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	l.logger.Info(allFields...)
}

func (l *EventsLoggerAdapter) Error(ctx context.Context, msg string, err error, fields ...interface{}) {
	allFields := append([]interface{}{msg}, fields...)
	if err != nil {
		allFields = append(allFields, "error", err)
	}
	l.logger.Error(allFields...)
}

// ProvideEventsLogger 提供events.Logger接口
func ProvideEventsLogger(logger types.Logger) events.Logger {
	return &EventsLoggerAdapter{logger: logger}
}

// ProvideEventPublisher 提供事件发布器
func ProvideEventPublisher(logger types.Logger) events.EventPublisher {
	eventsLogger := ProvideEventsLogger(logger)
	return events.NewInMemoryEventPublisher(eventsLogger)
}

// ProvideAuthenticationService 提供认证服务
func ProvideAuthenticationService(
	logger types.Logger,
	eventPublisher events.EventPublisher,
	userRepo corerepository.UserRepository,
	sessionRepo corerepository.UserSessionRepository,
	operationLogRepo corerepository.OperationLogRepository,
	config types.Config,
) *services.AuthenticationService {
	loggingLogger := ProvideLoggingLogger(logger)
	service := services.NewAuthenticationService(
		loggingLogger,
		eventPublisher,
		userRepo,
		sessionRepo,
		operationLogRepo,
	)
	if timeout := config.GetDuration("jwt.refresh_expiration"); timeout > 0 {
		service.SetSessionTimeout(timeout)
	}
	return service
}

// ProvideJWTAuthService 提供实现 types.AuthService 的JWT适配器
func ProvideJWTAuthService(
	authService *services.AuthenticationService,
	config types.Config,
	logger types.Logger,
) types.AuthService {
	return services.NewJWTAuthService(authService, config, logger)
}

// ProvideUserManagementService 提供用户管理服务
func ProvideUserManagementService(
	logger types.Logger,
	eventPublisher events.EventPublisher,
	userRepo corerepository.UserRepository,
	trayPermRepo corerepository.UserTrayPermissionRepository,
	operationLogRepo corerepository.OperationLogRepository,
) *services.UserManagementService {
	loggingLogger := ProvideLoggingLogger(logger)
	return services.NewUserManagementService(
		loggingLogger,
		eventPublisher,
		userRepo,
		trayPermRepo,
		operationLogRepo,
	)
}

// ProvideInstructionProcessingService 提供指令处理服务
func ProvideInstructionProcessingService(
	logger types.Logger,
	eventPublisher events.EventPublisher,
	instructionRepo wmsrepository.HostInstructionRepository,
	plcService warehouseservice.PLCService,
) *services.InstructionProcessingService {
	loggingLogger := ProvideLoggingLogger(logger)
	return services.NewInstructionProcessingService(
		loggingLogger,
		eventPublisher,
		instructionRepo,
		plcService,
	)
}

// ProvideSystemConfigService 提供系统配置服务
func ProvideSystemConfigService(
	logger types.Logger,
	eventPublisher events.EventPublisher,
	settingRepo corerepository.SystemSettingRepository,
	operationLogRepo corerepository.OperationLogRepository,
) *services.SystemConfigService {
	loggingLogger := ProvideLoggingLogger(logger)
	return services.NewSystemConfigService(
		loggingLogger,
		eventPublisher,
		settingRepo,
		operationLogRepo,
	)
}

// ProvidePLCMonitoringService 提供PLC监控服务
func ProvidePLCMonitoringService(
	logger types.Logger,
	eventPublisher events.EventPublisher,
	tagRepo plcrepository.PLCTagRepository,
	operationLogRepo corerepository.OperationLogRepository,
) *services.PLCMonitoringService {
	loggingLogger := ProvideLoggingLogger(logger)
	return services.NewPLCMonitoringService(
		loggingLogger,
		eventPublisher,
		tagRepo,
		operationLogRepo,
	)
}

// ProvideAlarmManagementService 提供告警管理服务
func ProvideAlarmManagementService(
	logger types.Logger,
	eventPublisher events.EventPublisher,
	alarmRepo plcrepository.SystemAlarmRepository,
	operationLogRepo corerepository.OperationLogRepository,
) *services.AlarmManagementService {
	loggingLogger := ProvideLoggingLogger(logger)
	return services.NewAlarmManagementService(
		loggingLogger,
		eventPublisher,
		alarmRepo,
		operationLogRepo,
	)
}

// ProvideWarehousePLCService 提供仓库PLC服务
func ProvideWarehousePLCService(
	plcTaskRepo warehouserepository.PLCTaskRepository,
) warehouseservice.PLCService {
	// simulationMode设为false表示生产模式
	return warehouseservice.NewPLCService(plcTaskRepo, false)
}

// ProvidePermissionRepository 提供权限仓储
func ProvidePermissionRepository(db *gorm.DB) authrepository.PermissionRepository {
	return dbrepo.NewPermissionRepository(db)
}

// ProvidePermissionService 提供权限管理服务
func ProvidePermissionService(
	logger types.Logger,
	permissionRepo authrepository.PermissionRepository,
) *services.PermissionService {
	return services.NewPermissionService(permissionRepo, logger)
}
