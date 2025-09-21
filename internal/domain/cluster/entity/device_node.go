package entity

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// DeviceNode 设备节点聚合根
type DeviceNode struct {
	ID               string                 `json:"id" gorm:"primaryKey"`
	Name             string                 `json:"name"`             // 设备名称
	DeviceType       DeviceType             `json:"device_type"`      // 设备类型
	SerialNumber     string                 `json:"serial_number"`    // 设备序列号
	Location         DeviceLocation         `json:"location"`         // 设备位置
	Status           DeviceStatus           `json:"status"`           // 设备状态
	Capabilities     []DeviceCapability     `json:"capabilities"`     // 设备能力
	NetworkInfo      NetworkInfo            `json:"network_info"`     // 网络信息
	HealthMetrics    HealthMetrics          `json:"health_metrics"`   // 健康指标
	OfflineData      OfflineDataBuffer      `json:"offline_data"`     // 离线数据缓存
	LastHeartbeat    time.Time              `json:"last_heartbeat"`   // 最后心跳时间
	OnlineStatus     OnlineStatus           `json:"online_status"`    // 在线状态
	SyncPolicy       SyncPolicy             `json:"sync_policy"`      // 同步策略
	LoadBalanceInfo  LoadBalanceInfo        `json:"load_balance_info"` // 负载均衡信息
	ClusterID        string                 `json:"cluster_id"`       // 集群ID
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	mutex            sync.RWMutex           `json:"-"`
}

// DeviceType 设备类型
type DeviceType string

const (
	DeviceTypeVLMHMI     DeviceType = "vlm_hmi"      // VLM HMI设备
	DeviceTypePLC        DeviceType = "plc"          // PLC控制器
	DeviceTypeWarehouse  DeviceType = "warehouse"    // 仓库管理设备
	DeviceTypeGateway    DeviceType = "gateway"      // 网关设备
	DeviceTypeBalancer   DeviceType = "balancer"     // 负载均衡器
)

// DeviceStatus 设备状态
type DeviceStatus string

const (
	DeviceStatusActive      DeviceStatus = "active"      // 活跃
	DeviceStatusStandby     DeviceStatus = "standby"     // 待机
	DeviceStatusMaintenance DeviceStatus = "maintenance" // 维护中
	DeviceStatusFault       DeviceStatus = "fault"       // 故障
	DeviceStatusOffline     DeviceStatus = "offline"     // 离线
)

// OnlineStatus 在线状态
type OnlineStatus string

const (
	OnlineStatusOnline  OnlineStatus = "online"  // 在线
	OnlineStatusOffline OnlineStatus = "offline" // 离线
	OnlineStatusSyncing OnlineStatus = "syncing" // 同步中
)

// DeviceLocation 设备位置
type DeviceLocation struct {
	Site     string  `json:"site"`      // 站点
	Building string  `json:"building"`  // 建筑物
	Floor    string  `json:"floor"`     // 楼层
	Zone     string  `json:"zone"`      // 区域
	X        float64 `json:"x"`         // X坐标
	Y        float64 `json:"y"`         // Y坐标
	Z        float64 `json:"z"`         // Z坐标
}

// DeviceCapability 设备能力
type DeviceCapability struct {
	Name        string                 `json:"name"`        // 能力名称
	Type        CapabilityType         `json:"type"`        // 能力类型
	Parameters  map[string]interface{} `json:"parameters"`  // 参数配置
	MaxLoad     int                    `json:"max_load"`    // 最大负载
	CurrentLoad int                    `json:"current_load"` // 当前负载
	Enabled     bool                   `json:"enabled"`     // 是否启用
}

// CapabilityType 能力类型
type CapabilityType string

const (
	CapabilityTypeControl    CapabilityType = "control"     // 控制能力
	CapabilityTypeMonitoring CapabilityType = "monitoring"  // 监控能力
	CapabilityTypeProcessing CapabilityType = "processing"  // 处理能力
	CapabilityTypeStorage    CapabilityType = "storage"     // 存储能力
	CapabilityTypeCaching    CapabilityType = "caching"     // 缓存能力
)

// NetworkInfo 网络信息
type NetworkInfo struct {
	IPAddress     string    `json:"ip_address"`     // IP地址
	Port          int       `json:"port"`           // 端口
	MACAddress    string    `json:"mac_address"`    // MAC地址
	SubnetMask    string    `json:"subnet_mask"`    // 子网掩码
	Gateway       string    `json:"gateway"`        // 网关
	DNSServers    []string  `json:"dns_servers"`    // DNS服务器
	Bandwidth     int64     `json:"bandwidth"`      // 带宽(bps)
	Latency       int       `json:"latency"`        // 延迟(ms)
	LastSpeedTest time.Time `json:"last_speed_test"` // 最后速度测试时间
}

// HealthMetrics 健康指标
type HealthMetrics struct {
	CPUUsage          float64   `json:"cpu_usage"`           // CPU使用率
	MemoryUsage       float64   `json:"memory_usage"`        // 内存使用率
	DiskUsage         float64   `json:"disk_usage"`          // 磁盘使用率
	NetworkThroughput int64     `json:"network_throughput"`  // 网络吞吐量
	ResponseTime      int       `json:"response_time"`       // 响应时间(ms)
	ErrorRate         float64   `json:"error_rate"`          // 错误率
	Uptime            int64     `json:"uptime"`              // 运行时间(秒)
	Temperature       float64   `json:"temperature"`         // 温度(°C)
	PowerConsumption  float64   `json:"power_consumption"`   // 功耗(W)
	LastUpdated       time.Time `json:"last_updated"`        // 最后更新时间
}

// OfflineDataBuffer 离线数据缓存
type OfflineDataBuffer struct {
	MaxSize       int                      `json:"max_size"`        // 最大缓存大小
	CurrentSize   int                      `json:"current_size"`    // 当前缓存大小
	DataEntries   []OfflineDataEntry       `json:"data_entries"`    // 数据条目
	SyncQueue     []SyncQueueItem          `json:"sync_queue"`      // 同步队列
	RetryPolicy   RetryPolicy              `json:"retry_policy"`    // 重试策略
	Compression   bool                     `json:"compression"`     // 是否压缩
	Encryption    bool                     `json:"encryption"`      // 是否加密
	LastSync      time.Time                `json:"last_sync"`       // 最后同步时间
	SyncProgress  map[string]SyncProgress  `json:"sync_progress"`   // 同步进度
}

// OfflineDataEntry 离线数据条目
type OfflineDataEntry struct {
	ID        string                 `json:"id"`
	Type      DataEntryType          `json:"type"`       // 数据类型
	Data      map[string]interface{} `json:"data"`       // 数据内容
	Timestamp time.Time              `json:"timestamp"`  // 时间戳
	Priority  int                    `json:"priority"`   // 优先级
	Retries   int                    `json:"retries"`    // 重试次数
	Status    DataEntryStatus        `json:"status"`     // 状态
	Checksum  string                 `json:"checksum"`   // 校验和
}

// DataEntryType 数据条目类型
type DataEntryType string

const (
	DataEntryTypeOperation  DataEntryType = "operation"   // 操作数据
	DataEntryTypeMetrics    DataEntryType = "metrics"     // 指标数据
	DataEntryTypeAlerts     DataEntryType = "alerts"      // 告警数据
	DataEntryTypeEvents     DataEntryType = "events"      // 事件数据
	DataEntryTypeConfig     DataEntryType = "config"      // 配置数据
)

// DataEntryStatus 数据条目状态
type DataEntryStatus string

const (
	DataEntryStatusPending    DataEntryStatus = "pending"    // 待同步
	DataEntryStatusSyncing    DataEntryStatus = "syncing"    // 同步中
	DataEntryStatusCompleted  DataEntryStatus = "completed"  // 已完成
	DataEntryStatusFailed     DataEntryStatus = "failed"     // 失败
)

// SyncQueueItem 同步队列项
type SyncQueueItem struct {
	EntryID     string    `json:"entry_id"`     // 条目ID
	Priority    int       `json:"priority"`     // 优先级
	ScheduledAt time.Time `json:"scheduled_at"` // 计划同步时间
	Attempts    int       `json:"attempts"`     // 尝试次数
}

// SyncProgress 同步进度
type SyncProgress struct {
	Total       int       `json:"total"`        // 总数
	Completed   int       `json:"completed"`    // 已完成
	Failed      int       `json:"failed"`       // 失败数
	InProgress  int       `json:"in_progress"`  // 进行中
	StartTime   time.Time `json:"start_time"`   // 开始时间
	EstimatedETA time.Time `json:"estimated_eta"` // 预计完成时间
}

// RetryPolicy 重试策略
type RetryPolicy struct {
	MaxRetries      int           `json:"max_retries"`       // 最大重试次数
	InitialInterval time.Duration `json:"initial_interval"`  // 初始重试间隔
	MaxInterval     time.Duration `json:"max_interval"`      // 最大重试间隔
	Multiplier      float64       `json:"multiplier"`        // 倍增因子
	Jitter          bool          `json:"jitter"`            // 是否添加抖动
}

// SyncPolicy 同步策略
type SyncPolicy struct {
	Mode           SyncMode      `json:"mode"`            // 同步模式
	Interval       time.Duration `json:"interval"`        // 同步间隔
	BatchSize      int           `json:"batch_size"`      // 批量大小
	PriorityLevels []int         `json:"priority_levels"` // 优先级级别
	Enabled        bool          `json:"enabled"`         // 是否启用
}

// SyncMode 同步模式
type SyncMode string

const (
	SyncModeRealtime   SyncMode = "realtime"   // 实时同步
	SyncModeBatch      SyncMode = "batch"      // 批量同步
	SyncModeScheduled  SyncMode = "scheduled"  // 定时同步
	SyncModeManual     SyncMode = "manual"     // 手动同步
)

// LoadBalanceInfo 负载均衡信息
type LoadBalanceInfo struct {
	Weight          int                    `json:"weight"`           // 权重
	MaxConnections  int                    `json:"max_connections"`  // 最大连接数
	CurrentLoad     float64                `json:"current_load"`     // 当前负载
	HealthScore     float64                `json:"health_score"`     // 健康评分
	LastHealthCheck time.Time              `json:"last_health_check"` // 最后健康检查
	BackendServers  []BackendServerInfo    `json:"backend_servers"`  // 后端服务器信息
	LoadStrategy    LoadBalanceStrategy    `json:"load_strategy"`    // 负载均衡策略
	Sticky          bool                   `json:"sticky"`           // 是否粘性会话
}

// BackendServerInfo 后端服务器信息
type BackendServerInfo struct {
	ID          string             `json:"id"`
	Address     string             `json:"address"`
	Port        int                `json:"port"`
	Weight      int                `json:"weight"`
	Status      BackendStatus      `json:"status"`
	HealthCheck BackendHealthCheck `json:"health_check"`
}

// BackendStatus 后端状态
type BackendStatus string

const (
	BackendStatusHealthy   BackendStatus = "healthy"   // 健康
	BackendStatusUnhealthy BackendStatus = "unhealthy" // 不健康
	BackendStatusDraining  BackendStatus = "draining"  // 排空中
)

// BackendHealthCheck 后端健康检查
type BackendHealthCheck struct {
	URL             string        `json:"url"`
	Interval        time.Duration `json:"interval"`
	Timeout         time.Duration `json:"timeout"`
	HealthyThreshold   int        `json:"healthy_threshold"`
	UnhealthyThreshold int        `json:"unhealthy_threshold"`
	LastCheck       time.Time     `json:"last_check"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
}

// LoadBalanceStrategy 负载均衡策略
type LoadBalanceStrategy string

const (
	LoadBalanceStrategyRoundRobin  LoadBalanceStrategy = "round_robin"   // 轮询
	LoadBalanceStrategyWeighted    LoadBalanceStrategy = "weighted"      // 加权
	LoadBalanceStrategyLeastConn   LoadBalanceStrategy = "least_conn"    // 最少连接
	LoadBalanceStrategyIPHash      LoadBalanceStrategy = "ip_hash"       // IP哈希
	LoadBalanceStrategyConsistent  LoadBalanceStrategy = "consistent"    // 一致性哈希
)

// 业务方法

// UpdateHealthMetrics 更新健康指标
func (d *DeviceNode) UpdateHealthMetrics(metrics HealthMetrics) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.HealthMetrics = metrics
	d.HealthMetrics.LastUpdated = time.Now()
	d.LastHeartbeat = time.Now()
	d.UpdatedAt = time.Now()

	// 根据健康指标更新设备状态
	d.updateStatusBasedOnHealth()
}

// updateStatusBasedOnHealth 根据健康指标更新状态
func (d *DeviceNode) updateStatusBasedOnHealth() {
	// 健康评分计算
	healthScore := d.calculateHealthScore()
	d.LoadBalanceInfo.HealthScore = healthScore

	// 状态判断
	if healthScore < 0.3 {
		d.Status = DeviceStatusFault
		d.OnlineStatus = OnlineStatusOffline
	} else if healthScore < 0.6 {
		d.Status = DeviceStatusMaintenance
	} else {
		d.Status = DeviceStatusActive
		d.OnlineStatus = OnlineStatusOnline
	}
}

// calculateHealthScore 计算健康评分
func (d *DeviceNode) calculateHealthScore() float64 {
	metrics := d.HealthMetrics

	// 权重配置
	weights := map[string]float64{
		"cpu":        0.2,
		"memory":     0.2,
		"disk":       0.15,
		"network":    0.15,
		"response":   0.2,
		"error":      0.1,
	}

	// 分数计算
	scores := map[string]float64{
		"cpu":        math.Max(0, 1.0-metrics.CPUUsage/100.0),
		"memory":     math.Max(0, 1.0-metrics.MemoryUsage/100.0),
		"disk":       math.Max(0, 1.0-metrics.DiskUsage/100.0),
		"network":    math.Min(1.0, float64(metrics.NetworkThroughput)/1000000.0), // 1Mbps为满分
		"response":   math.Max(0, 1.0-float64(metrics.ResponseTime)/1000.0),       // 1秒为0分
		"error":      math.Max(0, 1.0-metrics.ErrorRate),
	}

	// 加权平均
	totalScore := 0.0
	for metric, score := range scores {
		totalScore += weights[metric] * score
	}

	return totalScore
}

// AddOfflineData 添加离线数据
func (d *DeviceNode) AddOfflineData(dataType DataEntryType, data map[string]interface{}, priority int) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// 检查缓存大小
	if d.OfflineData.CurrentSize >= d.OfflineData.MaxSize {
		// 清理老数据
		d.cleanupOldOfflineData()
	}

	// 创建数据条目
	entry := OfflineDataEntry{
		ID:        fmt.Sprintf("%d-%s", time.Now().UnixNano(), dataType),
		Type:      dataType,
		Data:      data,
		Timestamp: time.Now(),
		Priority:  priority,
		Status:    DataEntryStatusPending,
		Checksum:  d.calculateChecksum(data),
	}

	// 添加到缓存
	d.OfflineData.DataEntries = append(d.OfflineData.DataEntries, entry)
	d.OfflineData.CurrentSize++

	// 添加到同步队列
	queueItem := SyncQueueItem{
		EntryID:     entry.ID,
		Priority:    priority,
		ScheduledAt: time.Now(),
		Attempts:    0,
	}
	d.OfflineData.SyncQueue = append(d.OfflineData.SyncQueue, queueItem)

	d.UpdatedAt = time.Now()
	return nil
}

// cleanupOldOfflineData 清理老的离线数据
func (d *DeviceNode) cleanupOldOfflineData() {
	// 按时间戳排序，删除最老的数据
	if len(d.OfflineData.DataEntries) > 0 {
		// 简单删除最老的条目
		d.OfflineData.DataEntries = d.OfflineData.DataEntries[1:]
		d.OfflineData.CurrentSize--
	}
}

// calculateChecksum 计算校验和
func (d *DeviceNode) calculateChecksum(data map[string]interface{}) string {
	// 简单的校验和实现，实际应用中应使用更强的算法
	return fmt.Sprintf("checksum-%d", time.Now().UnixNano())
}

// IsOnline 检查设备是否在线
func (d *DeviceNode) IsOnline() bool {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	// 检查心跳超时
	heartbeatTimeout := 30 * time.Second
	return time.Since(d.LastHeartbeat) <= heartbeatTimeout
}

// GetLoadCapacity 获取负载容量
func (d *DeviceNode) GetLoadCapacity() float64 {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	if d.LoadBalanceInfo.MaxConnections == 0 {
		return 0.0
	}

	return 1.0 - d.LoadBalanceInfo.CurrentLoad/float64(d.LoadBalanceInfo.MaxConnections)
}

// CanAcceptLoad 检查是否可以接受负载
func (d *DeviceNode) CanAcceptLoad() bool {
	return d.IsOnline() &&
		   d.Status == DeviceStatusActive &&
		   d.GetLoadCapacity() > 0.1 && // 至少保留10%容量
		   d.LoadBalanceInfo.HealthScore > 0.5
}

// UpdateLoadInfo 更新负载信息
func (d *DeviceNode) UpdateLoadInfo(currentLoad float64, healthScore float64) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.LoadBalanceInfo.CurrentLoad = currentLoad
	d.LoadBalanceInfo.HealthScore = healthScore
	d.LoadBalanceInfo.LastHealthCheck = time.Now()
	d.UpdatedAt = time.Now()
}