package handlers

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/infrastructure/http/helpers"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// MachineHandler 机器控制处理器
type MachineHandler struct {
	machineService    interface{} // 临时使用interface{}，实际应该是具体的机器服务接口
	logger            types.Logger
	configService     *services.ConfigService
	machineCapability *services.MachineCapabilityService
}

// NewMachineHandler 创建机器控制处理器
func NewMachineHandler(machineService interface{}, logger types.Logger, configService *services.ConfigService, capabilityService *services.MachineCapabilityService) *MachineHandler {
	return &MachineHandler{
		machineService:    machineService,
		logger:            logger,
		configService:     configService,
		machineCapability: capabilityService,
	}
}

func (h *MachineHandler) requireTrayCapability(c *gin.Context) (map[string]interface{}, bool) {
	return helpers.RequireCapability(c, h.logger, h.configService, services.CapabilityTrayQueue)
}

func (h *MachineHandler) capabilityContext(c *gin.Context) (map[string]interface{}, bool, bool) {
	config, ok := h.requireTrayCapability(c)
	if !ok {
		return nil, false, false
	}
	return config, helpers.SimulationEnabled(config), true
}

// RegisterRoutes 注册路由
func (h *MachineHandler) RegisterRoutes(group types.RouteGroup) {
	// 机器管理路由
	machines := group.Group("/machines")

	// RESTful API 标准路由
	machines.GET("", h.ListMachines)         // 获取机器列表
	machines.POST("", h.CreateMachine)       // 创建机器
	machines.GET("/:id", h.GetMachine)       // 获取单个机器
	machines.PUT("/:id", h.UpdateMachine)    // 更新机器
	machines.DELETE("/:id", h.DeleteMachine) // 删除机器

	// 机器操作路由
	machines.POST("/:id/start", h.StartMachine)     // 启动机器
	machines.POST("/:id/stop", h.StopMachine)       // 停止机器
	machines.POST("/:id/reset", h.ResetMachine)     // 重置机器
	machines.GET("/:id/status", h.GetMachineStatus) // 获取单个机器状态
	machines.GET("/status", h.GetMachinesStatus)    // 获取所有机器状态
	machines.POST("/operate", h.MachineOperate)     // 机器操作

	// 机器任务路由
	tasks := machines.Group("/:id/tasks")
	tasks.GET("", h.ListMachineTasks)             // 获取机器任务列表
	tasks.POST("", h.CreateMachineTask)           // 创建机器任务
	tasks.GET("/:taskId", h.GetMachineTask)       // 获取单个任务
	tasks.PUT("/:taskId", h.UpdateMachineTask)    // 更新任务
	tasks.DELETE("/:taskId", h.CancelMachineTask) // 取消任务

	// 机器监控路由
	monitoring := machines.Group("/:id/monitoring")
	monitoring.GET("/metrics", h.GetMachineMetrics) // 获取机器指标
	monitoring.GET("/logs", h.GetMachineLogs)       // 获取机器日志
	monitoring.GET("/alarms", h.GetMachineAlarms)   // 获取机器报警

	// 兼容性路由（保持与原系统兼容）
	legacy := group.Group("")
	legacy.POST("/machine/start", h.LegacyStartMachine)
	legacy.POST("/machine/stop", h.LegacyStopMachine)
	legacy.GET("/machine/status", h.LegacyGetStatus)

	// 手动控制路由 (新版 RESTful API)
	manual := group.Group("/manual-control")
	manual.POST("/operations", h.ProcessMachineOperation) // 执行PLC操作
	manual.POST("/operations/batch", h.ProcessMoreTimes)  // 批量/重复操作
	manual.GET("/tags", h.GetTagsByPage)                  // 获取标签配置
	manual.POST("/tags/values", h.GetByTags)              // 根据标签获取值
	manual.GET("/parameters", h.GetParameter)             // 获取系统参数
	manual.GET("/status", h.GetMachineStatus)             // 获取机器状态

	// PLC操作路由 (新版 RESTful API)
	plc := group.Group("/plc")
	plc.POST("/write", h.ProcessMachineOperation)     // 写PLC寄存器
	plc.POST("/read", h.GetByTags)                    // 读PLC寄存器
	plc.GET("/registers", h.GetTagsByPage)            // 获取寄存器配置
	plc.POST("/batch-operations", h.ProcessMoreTimes) // 批量PLC操作

	// 状态查询路由 (RESTful 设计)
	status := manual.Group("/status")
	status.GET("/charging", h.GetChargingStatus) // 获取使能状态
	status.GET("/shield", h.GetShieldStatus)     // 获取屏蔽状态
}

// Machine 机器模型
type Machine struct {
	ID          uint   `json:"id" example:"1"`
	Name        string `json:"name" example:"VLM-001"`
	Type        string `json:"type" example:"vertical_lift"`
	Location    string `json:"location" example:"Warehouse A"`
	Status      string `json:"status" example:"running"`
	IP          string `json:"ip" example:"192.168.1.100"`
	Port        int    `json:"port" example:"502"`
	Description string `json:"description" example:"Vertical Lift Module for high-density storage"`
	CreatedAt   string `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// MachineTask 机器任务
type MachineTask struct {
	ID          uint                   `json:"id" example:"1"`
	MachineID   uint                   `json:"machine_id" example:"1"`
	Type        string                 `json:"type" example:"pick"`
	Status      string                 `json:"status" example:"pending"`
	Priority    int                    `json:"priority" example:"5"`
	Payload     map[string]interface{} `json:"payload"`
	CreatedAt   string                 `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string                 `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	CompletedAt *string                `json:"completed_at,omitempty" example:"2023-01-01T00:01:00Z"`
}

// MachineStatus 机器状态
type MachineStatus struct {
	MachineID     uint                   `json:"machine_id" example:"1"`
	Status        string                 `json:"status" example:"running"`
	Health        string                 `json:"health" example:"healthy"`
	Position      map[string]interface{} `json:"position"`
	Sensors       map[string]interface{} `json:"sensors"`
	LastHeartbeat string                 `json:"last_heartbeat" example:"2023-01-01T00:00:00Z"`
	Uptime        int64                  `json:"uptime" example:"86400"`
	Simulation    bool                   `json:"simulation"`
}

// CreateMachineRequest 创建机器请求
type CreateMachineRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=50" example:"VLM-001"`
	Type        string `json:"type" binding:"required,oneof=vertical_lift horizontal_carousel" example:"vertical_lift"`
	Location    string `json:"location" binding:"required,min=3,max=100" example:"Warehouse A"`
	IP          string `json:"ip" binding:"required,ip" example:"192.168.1.100"`
	Port        int    `json:"port" binding:"required,min=1,max=65535" example:"502"`
	Description string `json:"description" binding:"max=500" example:"Vertical Lift Module for high-density storage"`
}

// UpdateMachineRequest 更新机器请求
type UpdateMachineRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=3,max=50" example:"VLM-001"`
	Location    *string `json:"location,omitempty" binding:"omitempty,min=3,max=100" example:"Warehouse A"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=500" example:"Updated description"`
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	Type     string                 `json:"type" binding:"required,oneof=pick place move" example:"pick"`
	Priority int                    `json:"priority" binding:"min=1,max=10" example:"5"`
	Payload  map[string]interface{} `json:"payload" binding:"required" example:"{\"tray_code\":\"T001\",\"position\":\"A1\"}"`
}

// ListMachines 获取机器列表
// @Summary 获取机器列表
// @Description 获取系统中所有机器的列表，支持分页和筛选
// @Tags 机器管理
// @Security ApiKeyAuth
// @Produce json
// @Param page query int false "页码" default(1)
// @Param size query int false "每页大小" default(10)
// @Param status query string false "机器状态筛选" Enums(running,stopped,error,maintenance)
// @Param type query string false "机器类型筛选" Enums(vertical_lift,horizontal_carousel)
// @Success 200 {object} response.Response{data=[]Machine} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines [get]
func (h *MachineHandler) ListMachines(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")
	machineType := c.Query("type")

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	raw := h.machineCapability.ListMachines(c.Request.Context(), helpers.CustomerID(c))
	filtered := make([]Machine, 0, len(raw))
	var simulation bool

	for _, machine := range raw {
		if status != "" && machine.Status != status {
			continue
		}
		if machineType != "" && machine.Type != machineType {
			continue
		}
		if !simulation {
			simulation = machine.Simulation
		}
		filtered = append(filtered, Machine{
			ID:          uint(machine.ID),
			Name:        machine.Name,
			Type:        machine.Type,
			Location:    machine.Location,
			Status:      machine.Status,
			IP:          machine.IP,
			Port:        machine.Port,
			Description: machine.Description,
			CreatedAt:   machine.CreatedAt,
			UpdatedAt:   machine.UpdatedAt,
		})
	}

	total := len(filtered)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}

	items := filtered[start:end]

	response.Success(c, gin.H{
		"items":      items,
		"total":      total,
		"page":       page,
		"size":       size,
		"simulation": simulation,
	})
}

// GetMachine 获取单个机器
// @Summary 获取机器详情
// @Description 根据ID获取机器的详细信息
// @Tags 机器管理
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "机器ID"
// @Success 200 {object} response.Response{data=Machine} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "机器不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/{id} [get]
func (h *MachineHandler) GetMachine(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid machine id")
		return
	}

	machine, found := h.machineCapability.GetMachine(c.Request.Context(), helpers.CustomerID(c), id)
	if !found {
		response.NotFound(c, "Machine not found")
		return
	}

	dto := Machine{
		ID:          uint(machine.ID),
		Name:        machine.Name,
		Type:        machine.Type,
		Location:    machine.Location,
		Status:      machine.Status,
		IP:          machine.IP,
		Port:        machine.Port,
		Description: machine.Description,
		CreatedAt:   machine.CreatedAt,
		UpdatedAt:   machine.UpdatedAt,
	}

	response.Success(c, gin.H{
		"item":       dto,
		"simulation": machine.Simulation,
	})
}

// CreateMachine 创建机器
// @Summary 创建新机器
// @Description 在系统中注册新的机器设备
// @Tags 机器管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body CreateMachineRequest true "创建机器请求"
// @Success 201 {object} response.Response{data=Machine} "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 409 {object} response.Response "机器已存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines [post]
func (h *MachineHandler) CreateMachine(c *gin.Context) {
	var req CreateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 模拟创建机器
	machine := Machine{
		ID:          3, // 模拟生成的ID
		Name:        req.Name,
		Type:        req.Type,
		Location:    req.Location,
		Status:      "stopped", // 新创建的机器默认为停止状态
		IP:          req.IP,
		Port:        req.Port,
		Description: req.Description,
		CreatedAt:   "2023-01-01T00:00:00Z",
		UpdatedAt:   "2023-01-01T00:00:00Z",
	}

	h.logger.Info("Machine created successfully", map[string]interface{}{
		"machine_id":   machine.ID,
		"machine_name": machine.Name,
		"type":         machine.Type,
	})

	response.Created(c, machine)
}

// UpdateMachine 更新机器
// @Summary 更新机器信息
// @Description 更新指定机器的配置信息
// @Tags 机器管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path int true "机器ID"
// @Param request body UpdateMachineRequest true "更新机器请求"
// @Success 200 {object} response.Response{data=Machine} "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "机器不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/{id} [put]
func (h *MachineHandler) UpdateMachine(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	var req UpdateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 模拟更新机器
	machine := Machine{
		ID:          uint(id),
		Name:        "VLM-001",
		Type:        "vertical_lift",
		Location:    "Warehouse A",
		Status:      "running",
		IP:          "192.168.1.100",
		Port:        502,
		Description: "Updated description",
		CreatedAt:   "2023-01-01T00:00:00Z",
		UpdatedAt:   "2023-01-01T01:00:00Z",
	}

	// 应用更新
	if req.Name != nil {
		machine.Name = *req.Name
	}
	if req.Location != nil {
		machine.Location = *req.Location
	}
	if req.Description != nil {
		machine.Description = *req.Description
	}

	response.Success(c, machine)
}

// DeleteMachine 删除机器
// @Summary 删除机器
// @Description 从系统中移除指定的机器设备
// @Tags 机器管理
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "机器ID"
// @Success 204 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "机器不存在"
// @Failure 409 {object} response.Response "机器正在运行，无法删除"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/{id} [delete]
func (h *MachineHandler) DeleteMachine(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	// 检查机器是否存在和状态
	// 这里应该检查机器是否正在运行
	// if machine.Status == "running" {
	//     response.Conflict(c, "Cannot delete running machine. Please stop the machine first.")
	//     return
	// }

	h.logger.Info("Machine deleted successfully", map[string]interface{}{
		"machine_id": id,
	})

	response.NoContent(c)
}

// StartMachine 启动机器
// @Summary 启动机器
// @Description 启动指定的机器设备
// @Tags 机器操作
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "机器ID"
// @Success 200 {object} response.Response "启动成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "机器不存在"
// @Failure 409 {object} response.Response "机器已在运行"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/{id}/start [post]
func (h *MachineHandler) StartMachine(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	id, ok := h.parseMachineID(c)
	if !ok {
		return
	}

	params := map[string]interface{}{"machineId": id}
	h.executeMachineOperation(c, id, "start", "", "", params)
}

// StopMachine 停止机器
// @Summary 停止机器
// @Description 停止指定的机器设备
// @Tags 机器操作
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "机器ID"
// @Success 200 {object} response.Response "停止成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "机器不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/{id}/stop [post]
func (h *MachineHandler) StopMachine(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	id, ok := h.parseMachineID(c)
	if !ok {
		return
	}

	params := map[string]interface{}{"machineId": id}
	h.executeMachineOperation(c, id, "stop", "", "", params)
}

// ResetMachine 重置机器
func (h *MachineHandler) ResetMachine(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	id, ok := h.parseMachineID(c)
	if !ok {
		return
	}

	params := map[string]interface{}{"machineId": id}
	h.executeMachineOperation(c, id, "reset", "", "", params)
}

// GetMachineStatus 获取机器状态
func (h *MachineHandler) GetMachineStatus(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	idParam := c.Param("id")
	machineID, err := strconv.Atoi(idParam)
	if err != nil {
		response.BadRequest(c, "Invalid machine id")
		return
	}

	status := h.machineCapability.MachineStatus(c.Request.Context(), helpers.CustomerID(c), machineID)
	health := "healthy"
	if status.Status != "running" {
		health = "warning"
	}

	dto := MachineStatus{
		MachineID: uint(machineID),
		Status:    status.Status,
		Health:    health,
		Position: map[string]interface{}{
			"x": status.Position.X,
			"y": status.Position.Y,
			"z": status.Position.Z,
		},
		Sensors: map[string]interface{}{
			"temperature": 38.5,
			"humidity":    45.0,
		},
		LastHeartbeat: status.LastUpdate.Format(time.RFC3339),
		Uptime:        0,
		Simulation:    status.Simulation,
	}

	response.Success(c, dto)
}

// ListMachineTasks 获取机器任务列表
func (h *MachineHandler) ListMachineTasks(c *gin.Context) {
	idStr := c.Param("id")
	_, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	// 模拟任务数据
	tasks := []MachineTask{
		{
			ID:        1,
			MachineID: 1,
			Type:      "pick",
			Status:    "completed",
			Priority:  5,
			Payload:   map[string]interface{}{"tray_code": "T001", "position": "A1"},
			CreatedAt: "2023-01-01T00:00:00Z",
			UpdatedAt: "2023-01-01T00:01:00Z",
		},
	}

	response.Success(c, tasks)
}

// CreateMachineTask 创建机器任务
func (h *MachineHandler) CreateMachineTask(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	task := MachineTask{
		ID:        2,
		MachineID: uint(machineID),
		Type:      req.Type,
		Status:    "pending",
		Priority:  req.Priority,
		Payload:   req.Payload,
		CreatedAt: "2023-01-01T00:00:00Z",
		UpdatedAt: "2023-01-01T00:00:00Z",
	}

	response.Created(c, task)
}

// GetMachineTask 获取单个任务
func (h *MachineHandler) GetMachineTask(c *gin.Context) {
	response.Success(c, nil)
}

// UpdateMachineTask 更新任务
func (h *MachineHandler) UpdateMachineTask(c *gin.Context) {
	response.Success(c, nil)
}

// CancelMachineTask 取消任务
func (h *MachineHandler) CancelMachineTask(c *gin.Context) {
	response.Success(c, nil)
}

// GetMachineMetrics 获取机器指标
func (h *MachineHandler) GetMachineMetrics(c *gin.Context) {
	response.Success(c, nil)
}

// GetMachineLogs 获取机器日志
func (h *MachineHandler) GetMachineLogs(c *gin.Context) {
	response.Success(c, nil)
}

// GetMachineAlarms 获取机器报警
func (h *MachineHandler) GetMachineAlarms(c *gin.Context) {
	response.Success(c, nil)
}

// LegacyStartMachine 兼容旧版启动机器接口
func (h *MachineHandler) LegacyStartMachine(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	result := h.machineCapability.OperateMachine(c.Request.Context(), helpers.CustomerID(c), services.MachineOperateRequest{Operation: "start"})
	c.JSON(200, gin.H{
		"success":    result.Status == "success",
		"message":    result.Message,
		"simulation": result.Simulation,
	})
}

// LegacyStopMachine 兼容旧版停止机器接口
func (h *MachineHandler) LegacyStopMachine(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	result := h.machineCapability.OperateMachine(c.Request.Context(), helpers.CustomerID(c), services.MachineOperateRequest{Operation: "stop"})
	c.JSON(200, gin.H{
		"success":    result.Status == "success",
		"message":    result.Message,
		"simulation": result.Simulation,
	})
}

// LegacyGetStatus 兼容旧版状态查询接口
func (h *MachineHandler) LegacyGetStatus(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	customerID := helpers.CustomerID(c)
	machines := h.machineCapability.ListMachines(c.Request.Context(), customerID)
	var targetID int
	if len(machines) > 0 {
		targetID = machines[0].ID
	}
	status := h.machineCapability.MachineStatus(c.Request.Context(), customerID, targetID)
	health := "ok"
	if status.Status != "running" {
		health = "warning"
	}

	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"status": status.Status,
			"health": health,
		},
		"simulation": status.Simulation,
	})
}

// GetMachinesStatus 获取所有机器状态（全局状态查询）
// @Summary 获取所有机器状态
// @Description 获取系统中所有机器的状态信息
// @Tags 机器管理
// @Produce json
// @Success 200 {object} response.Response{data=MachineStatus} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/status [get]
func (h *MachineHandler) GetMachinesStatus(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	customerID := helpers.CustomerID(c)
	machines := h.machineCapability.ListMachines(c.Request.Context(), customerID)
	statuses := make([]MachineStatus, 0, len(machines))

	for _, machine := range machines {
		st := h.machineCapability.MachineStatus(c.Request.Context(), customerID, machine.ID)
		health := "healthy"
		if st.Status != "running" {
			health = "warning"
		}
		statuses = append(statuses, MachineStatus{
			MachineID:     uint(machine.ID),
			Status:        st.Status,
			Health:        health,
			Position:      map[string]interface{}{"x": st.Position.X, "y": st.Position.Y, "z": st.Position.Z},
			Sensors:       map[string]interface{}{"temperature": 38.5, "humidity": 45.0},
			LastHeartbeat: st.LastUpdate.Format(time.RFC3339),
			Uptime:        0,
			Simulation:    st.Simulation,
		})
	}

	response.Success(c, gin.H{
		"items":      statuses,
		"total":      len(statuses),
		"simulation": len(machines) > 0 && machines[0].Simulation,
	})
}

// MachineOperateRequest 机器操作请求
type MachineOperateRequest struct {
	Operation  string                 `json:"operation" binding:"required" example:"move"`
	TagName    string                 `json:"tagName,omitempty" example:"position_x"`
	Value      string                 `json:"value,omitempty" example:"100"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// MachineOperate 机器操作
// @Summary 机器操作
// @Description 执行机器操作命令
// @Tags 机器管理
// @Accept json
// @Produce json
// @Param request body MachineOperateRequest true "操作请求"
// @Success 200 {object} response.Response "操作成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/machines/operate [post]
func (h *MachineHandler) MachineOperate(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var req services.MachineOperateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	result := h.machineCapability.OperateMachine(c.Request.Context(), helpers.CustomerID(c), req)
	h.logger.Info("Machine operate", map[string]interface{}{
		"operation":  req.Operation,
		"tag":        req.TagName,
		"simulation": result.Simulation,
	})

	response.Success(c, result)
}

func (h *MachineHandler) parseMachineID(c *gin.Context) (uint64, bool) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return 0, false
	}
	return id, true
}

func (h *MachineHandler) executeMachineOperation(c *gin.Context, machineID uint64, operation, tagName, value string, params map[string]interface{}) {
	customerID := helpers.CustomerID(c)
	req := services.MachineOperateRequest{
		Operation: operation,
		TagName:   tagName,
		Value:     value,
	}
	if params != nil {
		cloned := make(map[string]interface{}, len(params))
		for k, v := range params {
			cloned[k] = v
		}
		req.Parameters = cloned
	}

	result := h.machineCapability.OperateMachine(c.Request.Context(), customerID, req)

	payload := gin.H{
		"machine_id": machineID,
		"operation":  result.Operation,
		"status":     result.Status,
		"message":    result.Message,
		"timestamp":  result.Timestamp,
		"simulation": result.Simulation,
	}
	if result.TagName != "" {
		payload["tagName"] = result.TagName
	}
	if result.Value != "" {
		payload["value"] = result.Value
	}
	if len(result.Parameters) > 0 {
		payload["parameters"] = result.Parameters
	}

	response.Success(c, payload)
}

// ========== 兼容Java后端的机器操作接口 ==========

// ProcessMachineOperationRequest PLC操作请求
type ProcessMachineOperationRequest struct {
	TagName string `json:"tagName" binding:"required" example:"HMI_bReset"`
	Value   string `json:"value" binding:"required" example:"1"`
}

// GetByTagsRequest 根据标签获取数据请求
type GetByTagsRequest []string

// MachineTagValue describes a PLC tag value payload.
type MachineTagValue struct {
	TagName     string  `json:"tagName"`
	Description string  `json:"description,omitempty"`
	PlcDataType string  `json:"plcDataType,omitempty"`
	PlcAddress  string  `json:"plcAddress,omitempty"`
	PlcValue    string  `json:"plcValue"`
	LoopNum     *string `json:"loopNum,omitempty"`
}

// MachineTagDefinition models PLC tag metadata for UI configuration pages.
type MachineTagDefinition struct {
	TagName     string  `json:"tagName"`
	Description string  `json:"description,omitempty"`
	PlcAddress  string  `json:"plcAddress,omitempty"`
	PlcDataType string  `json:"plcDataType,omitempty"`
	Value       string  `json:"value,omitempty"`
	Unit        string  `json:"unit,omitempty"`
	PageArea    string  `json:"pageArea,omitempty"`
	LoopNum     *string `json:"loopNum,omitempty"`
}

// TagValuesResponse mirrors the Java Result.OK contract for tag reads.
type TagValuesResponse struct {
	Result     []MachineTagValue `json:"result"`
	Simulation bool              `json:"simulation"`
}

// GetTagsByPageResponse 分页获取标签响应
type GetTagsByPageResponse struct {
	Result     []MachineTagDefinition `json:"result"`
	Page       string                 `json:"page"`
	Total      int                    `json:"total"`
	Simulation bool                   `json:"simulation"`
}

// ProcessMachineOperation 处理机器操作（兼容Java后端/process接口）
// @Summary 处理机器操作
// @Description 处理PLC寄存器写入操作，兼容Java后端接口
// @Tags 机器操作
// @Accept json
// @Produce json
// @Param request body ProcessMachineOperationRequest true "操作请求"
// @Success 200 {object} response.Response "操作成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /gw/screenDev/v1/sys/machine/process [post]
func (h *MachineHandler) ProcessMachineOperation(c *gin.Context) {
	var req ProcessMachineOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	params := map[string]interface{}{"tagName": req.TagName}
	result := h.machineCapability.OperateMachine(
		c.Request.Context(),
		helpers.CustomerID(c),
		services.MachineOperateRequest{
			Operation:  "manualWrite",
			TagName:    req.TagName,
			Value:      req.Value,
			Parameters: params,
		},
	)

	payload := gin.H{
		"success":    result.Status == "success",
		"tag_name":   result.TagName,
		"value":      result.Value,
		"timestamp":  result.Timestamp,
		"status":     result.Status,
		"message":    result.Message,
		"simulation": result.Simulation,
	}
	if len(result.Parameters) > 0 {
		payload["parameters"] = result.Parameters
	}

	response.Success(c, payload)
}

// ProcessMoreTimes 多次处理操作（兼容Java后端/processMoreTimes接口）
// @Summary 多次处理操作
// @Description 处理需要多次执行的PLC操作，如使能/断使能
// @Tags 机器操作
// @Accept json
// @Produce json
// @Param request body ProcessMachineOperationRequest true "操作请求"
// @Param X-Operation-Name header string false "操作名称（Base64编码）"
// @Success 200 {object} response.Response "操作成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /gw/screenDev/v1/sys/machine/processMoreTimes [post]
func (h *MachineHandler) ProcessMoreTimes(c *gin.Context) {
	var req ProcessMachineOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	operationName := c.GetHeader("X-Operation-Name")
	if operationName == "" {
		operationName = "Manual Control Operation"
	}

	params := map[string]interface{}{"tagName": req.TagName, "operation": operationName}
	result := h.machineCapability.OperateMachine(
		c.Request.Context(),
		helpers.CustomerID(c),
		services.MachineOperateRequest{
			Operation:  "manualBatch",
			TagName:    req.TagName,
			Value:      req.Value,
			Parameters: params,
		},
	)

	payload := gin.H{
		"success":        result.Status == "success",
		"tag_name":       result.TagName,
		"value":          result.Value,
		"operation_name": operationName,
		"timestamp":      result.Timestamp,
		"status":         result.Status,
		"message":        result.Message,
		"simulation":     result.Simulation,
	}
	if len(result.Parameters) > 0 {
		payload["parameters"] = result.Parameters
	}

	response.Success(c, payload)
}

// GetByTags 根据标签获取数据（兼容Java后端/getByTags接口）
// @Summary 根据标签获取数据
// @Description 根据PLC标签列表获取当前值
// @Tags 机器操作
// @Accept json
// @Produce json
// @Param request body GetByTagsRequest true "标签列表"
// @Success 200 {object} response.Response "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /gw/screenDev/v1/sys/machine/getByTags [post]
func (h *MachineHandler) GetByTags(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var tags GetByTagsRequest
	if err := c.ShouldBindJSON(&tags); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("Get tag values", map[string]interface{}{"count": len(tags)})

	values := h.machineCapability.TagValues(c.Request.Context(), helpers.CustomerID(c), tags)
	result := make([]MachineTagValue, 0, len(values))
	for _, v := range values {
		result = append(result, MachineTagValue{
			TagName:  v.TagName,
			PlcValue: v.PlcValue,
		})
	}

	response.Success(c, gin.H{
		"result":     result,
		"simulation": len(values) > 0 && values[0].Simulation,
	})
}

// GetTagsByPage 分页获取标签（兼容Java后端/getTagsByPage接口）
// @Summary 分页获取标签
// @Description 根据页面类型获取对应的PLC标签配置
// @Tags 机器操作
// @Produce json
// @Param page query string true "页面类型" example("manulCtl1")
// @Success 200 {object} response.Response{data=GetTagsByPageResponse} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /gw/screenDev/v1/sys/machine/getTagsByPage [get]
func (h *MachineHandler) GetTagsByPage(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	page := c.DefaultQuery("page", "default")
	size, _ := strconv.Atoi(c.DefaultQuery("size", "50"))
	if size <= 0 {
		size = 50
	}

	definitions := h.machineCapability.TagDefinitions(c.Request.Context(), helpers.CustomerID(c), page, size)
	items := make([]MachineTagDefinition, 0, len(definitions))
	for _, def := range definitions {
		items = append(items, MachineTagDefinition{
			TagName:     def.TagName,
			Description: def.Description,
			PlcAddress:  def.PlcAddress,
			PlcDataType: def.PlcDataType,
		})
	}

	response.Success(c, gin.H{
		"result":     items,
		"page":       page,
		"total":      len(items),
		"simulation": len(definitions) > 0 && definitions[0].Simulation,
	})
}

// GetParameter 获取参数（兼容Java后端/getParameter接口）
// @Summary 获取参数
// @Description 获取系统参数配置
// @Tags 机器操作
// @Produce json
// @Success 200 {object} response.Response "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /gw/screenDev/v1/sys/machine/getParameter [post]
func (h *MachineHandler) GetParameter(c *gin.Context) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	h.logger.Info("Getting system parameters")

	// 在实际实现中，这里应该：
	// 1. 从配置文件或数据库读取系统参数
	// 2. 返回参数配置信息

	// 模拟系统参数
	parameters := map[string]interface{}{
		"max_speed":       100,
		"acceleration":    50,
		"safety_distance": 10,
		"timeout":         5000,
		"retry_count":     3,
		"plc_ip":          "192.168.1.100",
		"plc_port":        502,
		"update_interval": 1000,
	}
	parameters["simulation"] = simulation

	response.Success(c, parameters)
}

// GetChargingStatus 获取使能状态
// @Summary 获取使能状态
// @Description 获取VLM系统当前使能状态
// @Tags 手动控制
// @Produce json
// @Success 200 {object} response.Response "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/manual-control/status/charging [get]
func (h *MachineHandler) GetChargingStatus(c *gin.Context) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	h.logger.Info("Getting charging status")

	// 在实际实现中，这里应该：
	// 1. 从PLC读取使能状态寄存器
	// 2. 返回当前使能状态

	// 模拟使能状态数据
	status := map[string]interface{}{
		"enabled":       true,
		"charging":      false,
		"battery_level": 85,
		"last_update":   "2023-01-01T00:00:00Z",
		"page1_enabled": true,
		"page2_enabled": false,
		"page3_enabled": true,
	}
	status["simulation"] = simulation

	response.Success(c, status)
}

// GetShieldStatus 获取屏蔽状态
// @Summary 获取屏蔽状态
// @Description 获取出料口台车屏蔽状态
// @Tags 手动控制
// @Produce json
// @Success 200 {object} response.Response "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/manual-control/status/shield [get]
func (h *MachineHandler) GetShieldStatus(c *gin.Context) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	h.logger.Info("Getting shield status")

	// 在实际实现中，这里应该：
	// 1. 从PLC读取屏蔽状态寄存器
	// 2. 返回当前屏蔽状态

	// 模拟屏蔽状态数据
	status := map[string]interface{}{
		"shield_enabled":   false,
		"outlet1_shielded": false,
		"outlet2_shielded": true,
		"tray_detection":   true,
		"safety_mode":      false,
		"last_update":      "2023-01-01T00:00:00Z",
	}
	status["simulation"] = simulation

	response.Success(c, status)
}
