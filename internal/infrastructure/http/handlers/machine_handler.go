package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// MachineHandler 机器控制处理器
type MachineHandler struct {
	machineService interface{} // 临时使用interface{}，实际应该是具体的机器服务接口
	logger         types.Logger
}

// NewMachineHandler 创建机器控制处理器
func NewMachineHandler(machineService interface{}, logger types.Logger) *MachineHandler {
	return &MachineHandler{
		machineService: machineService,
		logger:         logger,
	}
}

// RegisterRoutes 注册路由
func (h *MachineHandler) RegisterRoutes(group types.RouteGroup) {
	// 机器管理路由
	machines := group.Group("/machines")

	// RESTful API 标准路由
	machines.GET("", h.ListMachines)              // 获取机器列表
	machines.POST("", h.CreateMachine)            // 创建机器
	machines.GET("/:id", h.GetMachine)            // 获取单个机器
	machines.PUT("/:id", h.UpdateMachine)         // 更新机器
	machines.DELETE("/:id", h.DeleteMachine)      // 删除机器

	// 机器操作路由
	machines.POST("/:id/start", h.StartMachine)   // 启动机器
	machines.POST("/:id/stop", h.StopMachine)     // 停止机器
	machines.POST("/:id/reset", h.ResetMachine)   // 重置机器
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
	monitoring.GET("/metrics", h.GetMachineMetrics)     // 获取机器指标
	monitoring.GET("/logs", h.GetMachineLogs)           // 获取机器日志
	monitoring.GET("/alarms", h.GetMachineAlarms)       // 获取机器报警

	// 兼容性路由（保持与原系统兼容）
	legacy := group.Group("")
	legacy.POST("/machine/start", h.LegacyStartMachine)
	legacy.POST("/machine/stop", h.LegacyStopMachine)
	legacy.GET("/machine/status", h.LegacyGetStatus)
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
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")
	machineType := c.Query("type")

	// 验证分页参数
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	// 模拟数据
	machines := []Machine{
		{
			ID:          1,
			Name:        "VLM-001",
			Type:        "vertical_lift",
			Location:    "Warehouse A",
			Status:      "running",
			IP:          "192.168.1.100",
			Port:        502,
			Description: "Primary vertical lift module",
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
		{
			ID:          2,
			Name:        "VLM-002",
			Type:        "vertical_lift",
			Location:    "Warehouse B",
			Status:      "stopped",
			IP:          "192.168.1.101",
			Port:        502,
			Description: "Secondary vertical lift module",
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
	}

	// 应用筛选
	var filteredMachines []Machine
	for _, machine := range machines {
		if status != "" && machine.Status != status {
			continue
		}
		if machineType != "" && machine.Type != machineType {
			continue
		}
		filteredMachines = append(filteredMachines, machine)
	}

	// 计算分页
	total := len(filteredMachines)
	start := (page - 1) * size
	end := start + size

	if start >= total {
		filteredMachines = []Machine{}
	} else {
		if end > total {
			end = total
		}
		filteredMachines = filteredMachines[start:end]
	}

	// 构建分页响应
	builder := response.NewBuilder(c).Success()
	builder.SetPagination(page, size, int64(total))
	builder.Data(filteredMachines).OK()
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
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	// 模拟从数据库获取机器
	if id == 1 {
		machine := Machine{
			ID:          1,
			Name:        "VLM-001",
			Type:        "vertical_lift",
			Location:    "Warehouse A",
			Status:      "running",
			IP:          "192.168.1.100",
			Port:        502,
			Description: "Primary vertical lift module",
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		}
		response.Success(c, machine)
		return
	}

	response.NotFound(c, "Machine not found")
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
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	// 这里应该调用机器服务启动机器
	h.logger.Info("Starting machine", map[string]interface{}{
		"machine_id": id,
	})

	response.Success(c, gin.H{
		"machine_id": id,
		"status":     "starting",
	})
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
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	h.logger.Info("Stopping machine", map[string]interface{}{
		"machine_id": id,
	})

	response.Success(c, gin.H{
		"machine_id": id,
		"status":     "stopping",
	})
}

// ResetMachine 重置机器
func (h *MachineHandler) ResetMachine(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	response.Success(c, gin.H{
		"machine_id": id,
		"status":     "resetting",
	})
}

// GetMachineStatus 获取机器状态
func (h *MachineHandler) GetMachineStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid machine ID", "Machine ID must be a positive integer")
		return
	}

	status := MachineStatus{
		MachineID:     uint(id),
		Status:        "running",
		Health:        "healthy",
		Position:      map[string]interface{}{"x": 0, "y": 0, "z": 0},
		Sensors:       map[string]interface{}{"temperature": 25.5, "humidity": 60},
		LastHeartbeat: "2023-01-01T00:00:00Z",
		Uptime:        86400,
	}

	response.Success(c, status)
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
	c.JSON(200, gin.H{
		"success": true,
		"message": "Machine started",
	})
}

// LegacyStopMachine 兼容旧版停止机器接口
func (h *MachineHandler) LegacyStopMachine(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"message": "Machine stopped",
	})
}

// LegacyGetStatus 兼容旧版状态查询接口
func (h *MachineHandler) LegacyGetStatus(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"status": "running",
			"health": "ok",
		},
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
	// 模拟全局机器状态数据
	status := MachineStatus{
		MachineID:     1,
		Status:        "running",
		Health:        "healthy",
		Position:      map[string]interface{}{"x": 100.5, "y": 200.0, "z": 50.0},
		Sensors:       map[string]interface{}{"temperature": 25.5, "humidity": 60.2, "laser_status": "active"},
		LastHeartbeat: "2023-01-01T00:00:00Z",
		Uptime:        86400,
	}

	response.Success(c, status)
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
	var req MachineOperateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 模拟处理机器操作
	operationResult := map[string]interface{}{
		"operation": req.Operation,
		"status":    "success",
		"message":   "Operation completed successfully",
		"timestamp": "2023-01-01T00:00:00Z",
	}

	if req.TagName != "" && req.Value != "" {
		operationResult["tag_name"] = req.TagName
		operationResult["value"] = req.Value
	}

	if req.Parameters != nil {
		operationResult["parameters"] = req.Parameters
	}

	response.Success(c, operationResult)
}