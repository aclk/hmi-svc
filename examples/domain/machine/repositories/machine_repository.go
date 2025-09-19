package repositories

import (
	"context"

	"go-backend/examples/domain/machine/entities"
	"go-backend/examples/domain/machine/values"
	"go-backend/internal/shared/types"
)

// MachineRepository 机器存储库接口
// 定义机器聚合的持久化契约，不依赖具体实现
type MachineRepository interface {
	// 基础CRUD操作
	Save(ctx context.Context, machine *entities.Machine) error
	FindByID(ctx context.Context, id values.MachineID) (*entities.Machine, error)
	Update(ctx context.Context, machine *entities.Machine) error
	Delete(ctx context.Context, id values.MachineID) error

	// 查询操作
	FindAll(ctx context.Context, criteria *MachineSearchCriteria) ([]*entities.Machine, error)
	FindByType(ctx context.Context, machineType values.MachineType) ([]*entities.Machine, error)
	FindByLocation(ctx context.Context, location values.Location) ([]*entities.Machine, error)
	FindByStatus(ctx context.Context, status values.MachineStatus) ([]*entities.Machine, error)
	FindInPositionRange(ctx context.Context, center values.Position, radius float64) ([]*entities.Machine, error)

	// 业务查询
	FindAvailableMachines(ctx context.Context, machineType values.MachineType) ([]*entities.Machine, error)
	FindMachinesRequiringMaintenance(ctx context.Context) ([]*entities.Machine, error)
	FindMachinesWithErrors(ctx context.Context) ([]*entities.Machine, error)

	// 分页查询
	FindWithPagination(ctx context.Context, criteria *MachineSearchCriteria, pagination *PaginationParams) (*PaginatedResult[*entities.Machine], error)

	// 统计操作
	Count(ctx context.Context, criteria *MachineSearchCriteria) (int64, error)
	CountByStatus(ctx context.Context, status values.MachineStatus) (int64, error)
	CountByType(ctx context.Context, machineType values.MachineType) (int64, error)

	// 事务操作
	SaveMany(ctx context.Context, machines []*entities.Machine) error
	UpdateMany(ctx context.Context, machines []*entities.Machine) error

	// 并发控制
	FindByIDWithLock(ctx context.Context, id values.MachineID) (*entities.Machine, error)
	UpdateWithOptimisticLock(ctx context.Context, machine *entities.Machine, expectedVersion int) error

	// 查询构建器
	Query() MachineQueryBuilder
}

// MachineQueryBuilder 机器查询构建器接口
type MachineQueryBuilder interface {
	WithID(id values.MachineID) MachineQueryBuilder
	WithType(machineType values.MachineType) MachineQueryBuilder
	WithStatus(status values.MachineStatus) MachineQueryBuilder
	WithLocation(location values.Location) MachineQueryBuilder
	WithinPositionRange(center values.Position, radius float64) MachineQueryBuilder
	CreatedAfter(timestamp int64) MachineQueryBuilder
	CreatedBefore(timestamp int64) MachineQueryBuilder
	UpdatedAfter(timestamp int64) MachineQueryBuilder
	UpdatedBefore(timestamp int64) MachineQueryBuilder
	OrderBy(field string, direction SortDirection) MachineQueryBuilder
	Limit(limit int) MachineQueryBuilder
	Offset(offset int) MachineQueryBuilder

	// 执行查询
	Find(ctx context.Context) ([]*entities.Machine, error)
	FindOne(ctx context.Context) (*entities.Machine, error)
	Count(ctx context.Context) (int64, error)
	Exists(ctx context.Context) (bool, error)
}

// MachineSearchCriteria 机器搜索条件
type MachineSearchCriteria struct {
	IDs         []values.MachineID   `json:"ids,omitempty"`
	Types       []values.MachineType `json:"types,omitempty"`
	Statuses    []values.MachineStatus `json:"statuses,omitempty"`
	Locations   []values.Location    `json:"locations,omitempty"`
	NamePattern string               `json:"name_pattern,omitempty"`

	// 位置过滤
	PositionCenter *values.Position `json:"position_center,omitempty"`
	PositionRadius *float64         `json:"position_radius,omitempty"`

	// 时间过滤
	CreatedAfter  *int64 `json:"created_after,omitempty"`
	CreatedBefore *int64 `json:"created_before,omitempty"`
	UpdatedAfter  *int64 `json:"updated_after,omitempty"`
	UpdatedBefore *int64 `json:"updated_before,omitempty"`

	// 配置过滤
	HasConfiguration bool     `json:"has_configuration,omitempty"`
	PLCAddress       string   `json:"plc_address,omitempty"`
	Protocol         string   `json:"protocol,omitempty"`

	// 传感器过滤
	HasSensors       bool     `json:"has_sensors,omitempty"`
	SensorNames      []string `json:"sensor_names,omitempty"`
	SensorStatus     string   `json:"sensor_status,omitempty"`

	// 排序
	SortBy    string        `json:"sort_by,omitempty"`
	SortOrder SortDirection `json:"sort_order,omitempty"`
}

// PaginationParams 分页参数
type PaginationParams struct {
	Page     int `json:"page" validate:"min=1"`
	PageSize int `json:"page_size" validate:"min=1,max=1000"`
}

// PaginatedResult 分页结果
type PaginatedResult[T any] struct {
	Items      []T              `json:"items"`
	Total      int64            `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalPages int              `json:"total_pages"`
	HasNext    bool             `json:"has_next"`
	HasPrev    bool             `json:"has_prev"`
	Meta       *PaginationMeta  `json:"meta,omitempty"`
}

// PaginationMeta 分页元数据
type PaginationMeta struct {
	FirstPage int `json:"first_page"`
	LastPage  int `json:"last_page"`
	NextPage  int `json:"next_page,omitempty"`
	PrevPage  int `json:"prev_page,omitempty"`
}

// SortDirection 排序方向
type SortDirection string

const (
	SortDirectionAsc  SortDirection = "asc"
	SortDirectionDesc SortDirection = "desc"
)

// MachineEventRepository 机器事件存储库接口
type MachineEventRepository interface {
	// 事件存储
	SaveEvent(ctx context.Context, event types.DomainEvent) error
	SaveEvents(ctx context.Context, events []types.DomainEvent) error

	// 事件查询
	FindEventsByAggregateID(ctx context.Context, aggregateID interface{}) ([]types.DomainEvent, error)
	FindEventsByType(ctx context.Context, eventType string) ([]types.DomainEvent, error)
	FindEventsAfter(ctx context.Context, timestamp int64) ([]types.DomainEvent, error)
	FindEventsBetween(ctx context.Context, start, end int64) ([]types.DomainEvent, error)

	// 事件流
	GetEventStream(ctx context.Context, aggregateID interface{}, fromVersion int) ([]types.DomainEvent, error)
	GetGlobalEventStream(ctx context.Context, fromTimestamp int64) ([]types.DomainEvent, error)

	// 快照支持
	SaveSnapshot(ctx context.Context, aggregateID interface{}, version int, data []byte) error
	LoadSnapshot(ctx context.Context, aggregateID interface{}) (*EventSnapshot, error)
}

// EventSnapshot 事件快照
type EventSnapshot struct {
	AggregateID   interface{} `json:"aggregate_id"`
	Version       int         `json:"version"`
	Data          []byte      `json:"data"`
	CreatedAt     int64       `json:"created_at"`
}

// MachineConfigRepository 机器配置存储库接口
type MachineConfigRepository interface {
	// 配置管理
	SaveConfig(ctx context.Context, machineID values.MachineID, config *entities.MachineConfig) error
	FindConfigByMachineID(ctx context.Context, machineID values.MachineID) (*entities.MachineConfig, error)
	UpdateConfig(ctx context.Context, machineID values.MachineID, config *entities.MachineConfig) error
	DeleteConfig(ctx context.Context, machineID values.MachineID) error

	// 配置模板
	SaveTemplate(ctx context.Context, machineType values.MachineType, template *entities.MachineConfig) error
	FindTemplateByType(ctx context.Context, machineType values.MachineType) (*entities.MachineConfig, error)
	FindAllTemplates(ctx context.Context) (map[values.MachineType]*entities.MachineConfig, error)

	// 配置历史
	SaveConfigHistory(ctx context.Context, machineID values.MachineID, config *entities.MachineConfig, version int) error
	FindConfigHistory(ctx context.Context, machineID values.MachineID) ([]*ConfigHistoryEntry, error)
	FindConfigVersion(ctx context.Context, machineID values.MachineID, version int) (*entities.MachineConfig, error)
}

// ConfigHistoryEntry 配置历史记录
type ConfigHistoryEntry struct {
	MachineID values.MachineID      `json:"machine_id"`
	Config    *entities.MachineConfig `json:"config"`
	Version   int                   `json:"version"`
	CreatedAt int64                 `json:"created_at"`
	CreatedBy string                `json:"created_by"`
	Reason    string                `json:"reason"`
}

// MachineSensorRepository 机器传感器存储库接口
type MachineSensorRepository interface {
	// 传感器数据管理
	SaveSensorData(ctx context.Context, machineID values.MachineID, sensor *entities.Sensor) error
	FindSensorsByMachineID(ctx context.Context, machineID values.MachineID) (map[string]*entities.Sensor, error)
	FindSensorByName(ctx context.Context, machineID values.MachineID, sensorName string) (*entities.Sensor, error)
	UpdateSensorData(ctx context.Context, machineID values.MachineID, sensorName string, value interface{}, unit string) error
	DeleteSensor(ctx context.Context, machineID values.MachineID, sensorName string) error

	// 传感器历史数据
	SaveSensorHistory(ctx context.Context, machineID values.MachineID, sensorName string, value interface{}, timestamp int64) error
	FindSensorHistory(ctx context.Context, machineID values.MachineID, sensorName string, start, end int64) ([]*SensorHistoryEntry, error)
	FindLatestSensorValues(ctx context.Context, machineID values.MachineID, sensorNames []string) (map[string]*entities.Sensor, error)

	// 聚合查询
	FindMachinesWithSensorType(ctx context.Context, sensorType string) ([]*entities.Machine, error)
	FindAbnormalSensors(ctx context.Context) ([]*AbnormalSensorInfo, error)
	GetSensorStatistics(ctx context.Context, machineID values.MachineID, sensorName string, start, end int64) (*SensorStatistics, error)
}

// SensorHistoryEntry 传感器历史记录
type SensorHistoryEntry struct {
	MachineID   values.MachineID `json:"machine_id"`
	SensorName  string           `json:"sensor_name"`
	Value       interface{}      `json:"value"`
	Unit        string           `json:"unit"`
	Timestamp   int64            `json:"timestamp"`
}

// AbnormalSensorInfo 异常传感器信息
type AbnormalSensorInfo struct {
	MachineID   values.MachineID `json:"machine_id"`
	SensorName  string           `json:"sensor_name"`
	CurrentValue interface{}     `json:"current_value"`
	ExpectedRange *ValueRange    `json:"expected_range"`
	Status      string           `json:"status"`
	LastUpdate  int64            `json:"last_update"`
}

// ValueRange 值范围
type ValueRange struct {
	Min interface{} `json:"min"`
	Max interface{} `json:"max"`
}

// SensorStatistics 传感器统计信息
type SensorStatistics struct {
	Count    int64       `json:"count"`
	Min      interface{} `json:"min"`
	Max      interface{} `json:"max"`
	Average  interface{} `json:"average"`
	Latest   interface{} `json:"latest"`
	Earliest interface{} `json:"earliest"`
}