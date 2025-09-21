package entity

import (
	"fmt"
	"time"
)

// WorkflowType 工作流类型 (临时定义)
type WorkflowType string

const (
	WorkflowTypePick WorkflowType = "pick"
	WorkflowTypePut  WorkflowType = "put"
)

// WorkflowPriority 工作流优先级 (临时定义)
type WorkflowPriority string

const (
	WorkflowPriorityLow    WorkflowPriority = "low"
	WorkflowPriorityNormal WorkflowPriority = "normal"
	WorkflowPriorityHigh   WorkflowPriority = "high"
	WorkflowPriorityUrgent WorkflowPriority = "urgent"
)

// OperatorStatus 操作员状态
type OperatorStatus string

const (
	OperatorStatusActive      OperatorStatus = "active"       // 活跃
	OperatorStatusInactive    OperatorStatus = "inactive"     // 非活跃
	OperatorStatusOnBreak     OperatorStatus = "on_break"     // 休息中
	OperatorStatusOffline     OperatorStatus = "offline"      // 离线
	OperatorStatusMaintenance OperatorStatus = "maintenance"  // 维护中
	OperatorStatusTraining    OperatorStatus = "training"     // 培训中
)

// OperatorSkillLevel 技能等级
type OperatorSkillLevel string

const (
	SkillLevelBeginner     OperatorSkillLevel = "beginner"     // 初学者
	SkillLevelIntermediate OperatorSkillLevel = "intermediate" // 中级
	SkillLevelAdvanced     OperatorSkillLevel = "advanced"     // 高级
	SkillLevelExpert       OperatorSkillLevel = "expert"       // 专家
)

// WorkStationType 工作站类型
type WorkStationType string

const (
	WorkStationTypePick     WorkStationType = "pick"     // 拣货站
	WorkStationTypePut      WorkStationType = "put"      // 上架站
	WorkStationTypeMixed    WorkStationType = "mixed"    // 混合站
	WorkStationTypeQuality  WorkStationType = "quality"  // 质检站
	WorkStationTypePacking  WorkStationType = "packing"  // 包装站
)

// ShiftType 班次类型
type ShiftType string

const (
	ShiftTypeMorning   ShiftType = "morning"   // 早班
	ShiftTypeAfternoon ShiftType = "afternoon" // 中班
	ShiftTypeNight     ShiftType = "night"     // 夜班
	ShiftTypeFlexible  ShiftType = "flexible"  // 弹性班
)

// Operator 操作员实体
type Operator struct {
	ID               string            `json:"id"`
	EmployeeID       string            `json:"employee_id"`       // 员工编号
	Name             string            `json:"name"`              // 姓名
	Email            string            `json:"email"`             // 邮箱
	Phone            string            `json:"phone"`             // 电话
	Department       string            `json:"department"`        // 部门
	Position         string            `json:"position"`          // 职位
	Status           OperatorStatus    `json:"status"`            // 状态

	// 技能信息
	Skills           []OperatorSkill   `json:"skills"`            // 技能列表
	Certifications   []Certification   `json:"certifications"`    // 认证证书

	// 工作信息
	WorkStations     []string          `json:"work_stations"`     // 可操作工作站
	PreferredShift   ShiftType         `json:"preferred_shift"`   // 偏好班次
	MaxWorkload      int               `json:"max_workload"`      // 最大工作负载
	CurrentWorkload  int               `json:"current_workload"`  // 当前工作负载

	// 当前状态
	CurrentShift     *Shift            `json:"current_shift,omitempty"`     // 当前班次
	CurrentWorkflow  *string           `json:"current_workflow,omitempty"`  // 当前工作流
	LastActivity     *time.Time        `json:"last_activity,omitempty"`     // 最后活动时间
	LoginTime        *time.Time        `json:"login_time,omitempty"`        // 登录时间

	// 绩效统计
	Performance      OperatorPerformance `json:"performance"`       // 绩效数据

	// 元数据
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	CreatedBy        string                 `json:"created_by"`
	UpdatedBy        string                 `json:"updated_by"`
}

// OperatorSkill 操作员技能
type OperatorSkill struct {
	SkillType     string             `json:"skill_type"`     // 技能类型
	Level         OperatorSkillLevel `json:"level"`          // 技能等级
	Experience    int                `json:"experience"`     // 经验值（月）
	LastAssessed  time.Time          `json:"last_assessed"`  // 最后评估时间
	Assessor      string             `json:"assessor"`       // 评估者
	Notes         string             `json:"notes"`          // 备注
}

// Certification 认证证书
type Certification struct {
	CertificationType string     `json:"certification_type"` // 认证类型
	CertificationID   string     `json:"certification_id"`   // 证书编号
	IssuedBy          string     `json:"issued_by"`          // 颁发机构
	IssuedDate        time.Time  `json:"issued_date"`        // 颁发日期
	ExpiryDate        *time.Time `json:"expiry_date,omitempty"` // 过期日期
	Status            string     `json:"status"`             // 状态：valid, expired, suspended
}

// Shift 班次
type Shift struct {
	ID          string     `json:"id"`
	ShiftType   ShiftType  `json:"shift_type"`   // 班次类型
	StartTime   time.Time  `json:"start_time"`   // 开始时间
	EndTime     *time.Time `json:"end_time,omitempty"` // 结束时间
	WorkStation string     `json:"work_station"` // 工作站
	BreakTimes  []BreakTime `json:"break_times"` // 休息时间
}

// BreakTime 休息时间
type BreakTime struct {
	StartTime time.Time  `json:"start_time"` // 开始时间
	EndTime   *time.Time `json:"end_time,omitempty"` // 结束时间
	BreakType string     `json:"break_type"` // 休息类型：lunch, coffee, rest
	Duration  int        `json:"duration"`   // 持续时间（分钟）
}

// OperatorPerformance 操作员绩效
type OperatorPerformance struct {
	// 工作流统计
	TotalWorkflows     int64     `json:"total_workflows"`     // 总工作流数
	CompletedWorkflows int64     `json:"completed_workflows"` // 完成工作流数
	FailedWorkflows    int64     `json:"failed_workflows"`    // 失败工作流数

	// 任务统计
	TotalTasks         int64     `json:"total_tasks"`         // 总任务数
	CompletedTasks     int64     `json:"completed_tasks"`     // 完成任务数
	FailedTasks        int64     `json:"failed_tasks"`        // 失败任务数

	// 时间统计
	TotalWorkingTime   float64   `json:"total_working_time"`  // 总工作时间（小时）
	AverageTaskTime    float64   `json:"average_task_time"`   // 平均任务时间（分钟）
	AverageWorkflowTime float64  `json:"average_workflow_time"` // 平均工作流时间（分钟）

	// 效率指标
	TasksPerHour       float64   `json:"tasks_per_hour"`      // 每小时任务数
	WorkflowsPerHour   float64   `json:"workflows_per_hour"`  // 每小时工作流数
	ErrorRate          float64   `json:"error_rate"`          // 错误率
	CompletionRate     float64   `json:"completion_rate"`     // 完成率

	// 质量指标
	QualityScore       float64   `json:"quality_score"`       // 质量评分
	AccuracyRate       float64   `json:"accuracy_rate"`       // 准确率
	RetryCount         int64     `json:"retry_count"`         // 重试次数

	// 最近更新
	LastUpdated        time.Time `json:"last_updated"`        // 最后更新时间
	Period             string    `json:"period"`              // 统计周期
}

// WorkloadAssignment 工作负载分配
type WorkloadAssignment struct {
	OperatorID    string                          `json:"operator_id"`
	WorkflowID    string                          `json:"workflow_id"`
	WorkflowType  WorkflowType                    `json:"workflow_type"`
	Priority      WorkflowPriority                `json:"priority"`
	AssignedAt    time.Time                       `json:"assigned_at"`
	EstimatedTime int                             `json:"estimated_time"` // 预估时间（分钟）
	WorkStation   string                          `json:"work_station"`
}

// 业务方法

// IsAvailable 检查操作员是否可用
func (o *Operator) IsAvailable() bool {
	return o.Status == OperatorStatusActive &&
		   o.CurrentWorkload < o.MaxWorkload &&
		   (o.CurrentWorkflow == nil || *o.CurrentWorkflow == "")
}

// CanOperateWorkStation 检查是否可以操作指定工作站
func (o *Operator) CanOperateWorkStation(workStation string) bool {
	for _, ws := range o.WorkStations {
		if ws == workStation {
			return true
		}
	}
	return false
}

// HasSkill 检查是否具备指定技能
func (o *Operator) HasSkill(skillType string, minLevel OperatorSkillLevel) bool {
	skillLevels := map[OperatorSkillLevel]int{
		SkillLevelBeginner:     1,
		SkillLevelIntermediate: 2,
		SkillLevelAdvanced:     3,
		SkillLevelExpert:       4,
	}

	minLevelValue := skillLevels[minLevel]

	for _, skill := range o.Skills {
		if skill.SkillType == skillType {
			currentLevelValue := skillLevels[skill.Level]
			return currentLevelValue >= minLevelValue
		}
	}
	return false
}

// GetValidCertifications 获取有效认证
func (o *Operator) GetValidCertifications() []Certification {
	var validCerts []Certification
	now := time.Now()

	for _, cert := range o.Certifications {
		if cert.Status == "valid" && (cert.ExpiryDate == nil || cert.ExpiryDate.After(now)) {
			validCerts = append(validCerts, cert)
		}
	}
	return validCerts
}

// StartShift 开始班次
func (o *Operator) StartShift(shiftType ShiftType, workStation string) error {
	if o.Status != OperatorStatusActive && o.Status != OperatorStatusInactive {
		return fmt.Errorf("operator is not available to start shift, current status: %s", o.Status)
	}

	if !o.CanOperateWorkStation(workStation) {
		return fmt.Errorf("operator cannot operate work station: %s", workStation)
	}

	now := time.Now()
	o.CurrentShift = &Shift{
		ID:          fmt.Sprintf("shift_%s_%d", o.ID, now.Unix()),
		ShiftType:   shiftType,
		StartTime:   now,
		WorkStation: workStation,
		BreakTimes:  make([]BreakTime, 0),
	}

	o.Status = OperatorStatusActive
	o.LoginTime = &now
	o.LastActivity = &now
	o.UpdatedAt = now

	return nil
}

// EndShift 结束班次
func (o *Operator) EndShift() error {
	if o.CurrentShift == nil {
		return fmt.Errorf("no active shift to end")
	}

	if o.CurrentWorkflow != nil && *o.CurrentWorkflow != "" {
		return fmt.Errorf("cannot end shift while assigned to workflow: %s", *o.CurrentWorkflow)
	}

	now := time.Now()
	o.CurrentShift.EndTime = &now
	o.Status = OperatorStatusInactive
	o.LastActivity = &now
	o.UpdatedAt = now

	// 清空当前班次
	o.CurrentShift = nil

	return nil
}

// StartBreak 开始休息
func (o *Operator) StartBreak(breakType string, duration int) error {
	if o.CurrentShift == nil {
		return fmt.Errorf("no active shift")
	}

	if o.Status == OperatorStatusOnBreak {
		return fmt.Errorf("already on break")
	}

	if o.CurrentWorkflow != nil && *o.CurrentWorkflow != "" {
		return fmt.Errorf("cannot start break while assigned to workflow: %s", *o.CurrentWorkflow)
	}

	now := time.Now()
	breakTime := BreakTime{
		StartTime: now,
		BreakType: breakType,
		Duration:  duration,
	}

	o.CurrentShift.BreakTimes = append(o.CurrentShift.BreakTimes, breakTime)
	o.Status = OperatorStatusOnBreak
	o.LastActivity = &now
	o.UpdatedAt = now

	return nil
}

// EndBreak 结束休息
func (o *Operator) EndBreak() error {
	if o.Status != OperatorStatusOnBreak {
		return fmt.Errorf("not on break")
	}

	if o.CurrentShift == nil || len(o.CurrentShift.BreakTimes) == 0 {
		return fmt.Errorf("no active break found")
	}

	now := time.Now()
	lastBreakIndex := len(o.CurrentShift.BreakTimes) - 1
	o.CurrentShift.BreakTimes[lastBreakIndex].EndTime = &now

	o.Status = OperatorStatusActive
	o.LastActivity = &now
	o.UpdatedAt = now

	return nil
}

// AssignWorkflow 分配工作流
func (o *Operator) AssignWorkflow(workflowID string, workflowType WorkflowType,
	priority WorkflowPriority, estimatedTime int) error {
	if !o.IsAvailable() {
		return fmt.Errorf("operator is not available for assignment")
	}

	o.CurrentWorkflow = &workflowID
	o.CurrentWorkload++
	o.LastActivity = &time.Time{}
	*o.LastActivity = time.Now()
	o.UpdatedAt = time.Now()

	return nil
}

// CompleteWorkflow 完成工作流
func (o *Operator) CompleteWorkflow(workflowID string, success bool, actualTime int) error {
	if o.CurrentWorkflow == nil || *o.CurrentWorkflow != workflowID {
		return fmt.Errorf("operator is not assigned to workflow: %s", workflowID)
	}

	now := time.Now()
	o.CurrentWorkflow = nil
	o.CurrentWorkload--
	o.LastActivity = &now
	o.UpdatedAt = now

	// 更新绩效统计
	if success {
		o.Performance.CompletedWorkflows++
		o.Performance.CompletedTasks++ // 假设每个工作流包含一个任务
	} else {
		o.Performance.FailedWorkflows++
		o.Performance.FailedTasks++
	}

	o.Performance.TotalWorkflows++
	o.Performance.TotalTasks++
	o.Performance.LastUpdated = now

	// 重新计算统计数据
	o.recalculatePerformanceMetrics()

	return nil
}

// UpdatePerformance 更新绩效数据
func (o *Operator) UpdatePerformance(workingHours float64, tasksCompleted int64, tasksTotal int64) {
	now := time.Now()

	o.Performance.TotalWorkingTime += workingHours
	o.Performance.CompletedTasks += tasksCompleted
	o.Performance.TotalTasks += tasksTotal
	o.Performance.LastUpdated = now

	o.recalculatePerformanceMetrics()
}

// recalculatePerformanceMetrics 重新计算绩效指标
func (o *Operator) recalculatePerformanceMetrics() {
	if o.Performance.TotalTasks > 0 {
		o.Performance.CompletionRate = float64(o.Performance.CompletedTasks) / float64(o.Performance.TotalTasks) * 100
		o.Performance.ErrorRate = float64(o.Performance.FailedTasks) / float64(o.Performance.TotalTasks) * 100
	}

	if o.Performance.TotalWorkflows > 0 {
		o.Performance.AccuracyRate = float64(o.Performance.CompletedWorkflows) / float64(o.Performance.TotalWorkflows) * 100
	}

	if o.Performance.TotalWorkingTime > 0 {
		o.Performance.TasksPerHour = float64(o.Performance.CompletedTasks) / o.Performance.TotalWorkingTime
		o.Performance.WorkflowsPerHour = float64(o.Performance.CompletedWorkflows) / o.Performance.TotalWorkingTime
	}

	// 计算综合质量评分
	o.Performance.QualityScore = (o.Performance.CompletionRate*0.4 +
		o.Performance.AccuracyRate*0.4 +
		(100-o.Performance.ErrorRate)*0.2)
}

// GetEfficiencyScore 获取效率评分
func (o *Operator) GetEfficiencyScore() float64 {
	// 综合效率评分：质量(40%) + 速度(30%) + 准确性(30%)
	speedScore := 0.0
	if o.Performance.TasksPerHour > 0 {
		// 假设标准速度为20任务/小时
		speedScore = (o.Performance.TasksPerHour / 20.0) * 100
		if speedScore > 100 {
			speedScore = 100
		}
	}

	return o.Performance.QualityScore*0.4 + speedScore*0.3 + o.Performance.AccuracyRate*0.3
}

// IsSkillExpired 检查技能是否过期（1年未评估）
func (o *Operator) IsSkillExpired(skillType string) bool {
	for _, skill := range o.Skills {
		if skill.SkillType == skillType {
			return time.Since(skill.LastAssessed) > 365*24*time.Hour
		}
	}
	return true // 如果没有找到技能，认为已过期
}

// GetWorkloadPercentage 获取工作负载百分比
func (o *Operator) GetWorkloadPercentage() float64 {
	if o.MaxWorkload == 0 {
		return 0
	}
	return float64(o.CurrentWorkload) / float64(o.MaxWorkload) * 100
}

// Validate 验证操作员数据
func (o *Operator) Validate() error {
	if o.ID == "" {
		return fmt.Errorf("operator ID is required")
	}
	if o.EmployeeID == "" {
		return fmt.Errorf("employee ID is required")
	}
	if o.Name == "" {
		return fmt.Errorf("operator name is required")
	}
	if o.MaxWorkload <= 0 {
		return fmt.Errorf("max workload must be greater than 0")
	}
	if o.CurrentWorkload < 0 {
		return fmt.Errorf("current workload cannot be negative")
	}
	if o.CurrentWorkload > o.MaxWorkload {
		return fmt.Errorf("current workload cannot exceed max workload")
	}

	// 验证工作站
	if len(o.WorkStations) == 0 {
		return fmt.Errorf("at least one work station must be assigned")
	}

	return nil
}