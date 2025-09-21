package entity

import (
	"fmt"
	"sort"
	"time"
)

// WorkloadBalancer 工作负载均衡器
type WorkloadBalancer struct {
	ID                string                      `json:"id"`
	Name              string                      `json:"name"`
	Strategy          BalancingStrategy           `json:"strategy"`
	Configuration     BalancingConfiguration      `json:"configuration"`
	ActiveAssignments map[string]WorkloadAssignment `json:"active_assignments"` // workflow_id -> assignment
	Statistics        BalancingStatistics         `json:"statistics"`
	CreatedAt         time.Time                   `json:"created_at"`
	UpdatedAt         time.Time                   `json:"updated_at"`
}

// BalancingStrategy 均衡策略
type BalancingStrategy string

const (
	StrategyRoundRobin      BalancingStrategy = "round_robin"       // 轮询
	StrategyLeastLoaded     BalancingStrategy = "least_loaded"      // 最少负载
	StrategySkillBased      BalancingStrategy = "skill_based"       // 基于技能
	StrategyPriorityBased   BalancingStrategy = "priority_based"    // 基于优先级
	StrategyEfficiencyBased BalancingStrategy = "efficiency_based"  // 基于效率
	StrategyHybrid          BalancingStrategy = "hybrid"            // 混合策略
)

// BalancingConfiguration 均衡配置
type BalancingConfiguration struct {
	// 权重配置
	SkillWeight       float64 `json:"skill_weight"`       // 技能权重
	EfficiencyWeight  float64 `json:"efficiency_weight"`  // 效率权重
	WorkloadWeight    float64 `json:"workload_weight"`    // 工作负载权重
	PriorityWeight    float64 `json:"priority_weight"`    // 优先级权重

	// 阈值配置
	MaxWorkloadThreshold    float64 `json:"max_workload_threshold"`    // 最大工作负载阈值(%)
	MinEfficiencyThreshold  float64 `json:"min_efficiency_threshold"`  // 最小效率阈值
	SkillRequirementLevel   OperatorSkillLevel `json:"skill_requirement_level"` // 技能要求等级

	// 时间配置
	RebalanceInterval       int    `json:"rebalance_interval"`       // 重新均衡间隔(分钟)
	MaxAssignmentAge        int    `json:"max_assignment_age"`       // 最大分配年龄(小时)
	WorkloadCheckInterval   int    `json:"workload_check_interval"`  // 工作负载检查间隔(秒)

	// 策略特定配置
	EnableDynamicRebalancing bool   `json:"enable_dynamic_rebalancing"` // 启用动态重新均衡
	EnableSkillMatching      bool   `json:"enable_skill_matching"`      // 启用技能匹配
	EnableLoadPrediction     bool   `json:"enable_load_prediction"`     // 启用负载预测
}

// BalancingStatistics 均衡统计
type BalancingStatistics struct {
	TotalAssignments      int64     `json:"total_assignments"`
	SuccessfulAssignments int64     `json:"successful_assignments"`
	FailedAssignments     int64     `json:"failed_assignments"`
	RebalanceCount        int64     `json:"rebalance_count"`

	AverageAssignmentTime float64   `json:"average_assignment_time"` // 平均分配时间(毫秒)
	AverageWorkloadSpread float64   `json:"average_workload_spread"` // 平均工作负载分布
	EfficiencyScore       float64   `json:"efficiency_score"`        // 效率评分

	LastRebalanceTime     *time.Time `json:"last_rebalance_time,omitempty"`
	LastAssignmentTime    *time.Time `json:"last_assignment_time,omitempty"`

	OperatorUtilization   map[string]float64 `json:"operator_utilization"` // 操作员利用率
}

// AssignmentCandidate 分配候选者
type AssignmentCandidate struct {
	Operator    *Operator `json:"operator"`
	Score       float64   `json:"score"`       // 综合评分
	SkillScore  float64   `json:"skill_score"` // 技能评分
	LoadScore   float64   `json:"load_score"`  // 负载评分
	EfficiencyScore float64 `json:"efficiency_score"` // 效率评分
	Reasoning   []string  `json:"reasoning"`   // 选择理由
}

// WorkflowAssignmentRequest 工作流分配请求
type WorkflowAssignmentRequest struct {
	WorkflowID       string                     `json:"workflow_id"`
	WorkflowType     WorkflowType               `json:"workflow_type"`
	Priority         WorkflowPriority           `json:"priority"`
	WorkStation      string                     `json:"work_station"`
	RequiredSkills   []SkillRequirement         `json:"required_skills"`
	EstimatedTime    int                        `json:"estimated_time"` // 预估时间(分钟)
	Urgency          UrgencyLevel               `json:"urgency"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// SkillRequirement 技能要求
type SkillRequirement struct {
	SkillType    string             `json:"skill_type"`
	MinLevel     OperatorSkillLevel `json:"min_level"`
	Required     bool               `json:"required"`     // 是否必需
	Weight       float64            `json:"weight"`       // 权重
}

// UrgencyLevel 紧急程度
type UrgencyLevel string

const (
	UrgencyLow      UrgencyLevel = "low"      // 低
	UrgencyNormal   UrgencyLevel = "normal"   // 正常
	UrgencyHigh     UrgencyLevel = "high"     // 高
	UrgencyCritical UrgencyLevel = "critical" // 关键
)

// 业务方法

// AssignWorkflow 分配工作流
func (wb *WorkloadBalancer) AssignWorkflow(operators []*Operator, request WorkflowAssignmentRequest) (*AssignmentCandidate, error) {
	if len(operators) == 0 {
		return nil, fmt.Errorf("no operators available")
	}

	// 过滤可用操作员
	availableOperators := wb.filterAvailableOperators(operators, request)
	if len(availableOperators) == 0 {
		return nil, fmt.Errorf("no available operators for workflow: %s", request.WorkflowID)
	}

	// 根据策略选择最佳操作员
	candidates := wb.evaluateCandidates(availableOperators, request)
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no suitable candidates found for workflow: %s", request.WorkflowID)
	}

	// 选择最高评分的候选者
	bestCandidate := candidates[0]

	// 创建分配记录
	assignment := WorkloadAssignment{
		OperatorID:    bestCandidate.Operator.ID,
		WorkflowID:    request.WorkflowID,
		WorkflowType:  request.WorkflowType,
		Priority:      request.Priority,
		AssignedAt:    time.Now(),
		EstimatedTime: request.EstimatedTime,
		WorkStation:   request.WorkStation,
	}

	wb.ActiveAssignments[request.WorkflowID] = assignment

	// 更新统计
	wb.updateAssignmentStatistics(true, time.Since(time.Now()).Milliseconds())

	return &bestCandidate, nil
}

// filterAvailableOperators 过滤可用操作员
func (wb *WorkloadBalancer) filterAvailableOperators(operators []*Operator, request WorkflowAssignmentRequest) []*Operator {
	var available []*Operator

	for _, operator := range operators {
		// 检查基本可用性
		if !operator.IsAvailable() {
			continue
		}

		// 检查工作站兼容性
		if !operator.CanOperateWorkStation(request.WorkStation) {
			continue
		}

		// 检查工作负载阈值
		workloadPercentage := operator.GetWorkloadPercentage()
		if workloadPercentage >= wb.Configuration.MaxWorkloadThreshold {
			continue
		}

		// 检查必需技能
		hasRequiredSkills := true
		for _, skillReq := range request.RequiredSkills {
			if skillReq.Required && !operator.HasSkill(skillReq.SkillType, skillReq.MinLevel) {
				hasRequiredSkills = false
				break
			}
		}
		if !hasRequiredSkills {
			continue
		}

		// 检查效率阈值
		efficiencyScore := operator.GetEfficiencyScore()
		if efficiencyScore < wb.Configuration.MinEfficiencyThreshold {
			continue
		}

		available = append(available, operator)
	}

	return available
}

// evaluateCandidates 评估候选者
func (wb *WorkloadBalancer) evaluateCandidates(operators []*Operator, request WorkflowAssignmentRequest) []AssignmentCandidate {
	var candidates []AssignmentCandidate

	for _, operator := range operators {
		candidate := wb.evaluateOperator(operator, request)
		candidates = append(candidates, candidate)
	}

	// 按评分排序（降序）
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	return candidates
}

// evaluateOperator 评估单个操作员
func (wb *WorkloadBalancer) evaluateOperator(operator *Operator, request WorkflowAssignmentRequest) AssignmentCandidate {
	candidate := AssignmentCandidate{
		Operator:  operator,
		Reasoning: make([]string, 0),
	}

	// 计算技能评分
	candidate.SkillScore = wb.calculateSkillScore(operator, request.RequiredSkills)

	// 计算负载评分（负载越低评分越高）
	workloadPercentage := operator.GetWorkloadPercentage()
	candidate.LoadScore = 100.0 - workloadPercentage

	// 计算效率评分
	candidate.EfficiencyScore = operator.GetEfficiencyScore()

	// 根据策略计算综合评分
	candidate.Score = wb.calculateCompositeScore(candidate, request)

	// 生成选择理由
	candidate.Reasoning = wb.generateReasoning(candidate, request)

	return candidate
}

// calculateSkillScore 计算技能评分
func (wb *WorkloadBalancer) calculateSkillScore(operator *Operator, requirements []SkillRequirement) float64 {
	if len(requirements) == 0 {
		return 100.0 // 无技能要求时给满分
	}

	totalScore := 0.0
	totalWeight := 0.0

	skillLevels := map[OperatorSkillLevel]int{
		SkillLevelBeginner:     1,
		SkillLevelIntermediate: 2,
		SkillLevelAdvanced:     3,
		SkillLevelExpert:       4,
	}

	for _, req := range requirements {
		weight := req.Weight
		if weight == 0 {
			weight = 1.0 // 默认权重
		}

		skillScore := 0.0
		for _, skill := range operator.Skills {
			if skill.SkillType == req.SkillType {
				operatorLevel := skillLevels[skill.Level]
				requiredLevel := skillLevels[req.MinLevel]

				if operatorLevel >= requiredLevel {
					// 超出要求的技能等级给额外加分
					skillScore = float64(operatorLevel) / 4.0 * 100.0
				} else {
					skillScore = 0.0 // 不满足最低要求
				}
				break
			}
		}

		totalScore += skillScore * weight
		totalWeight += weight
	}

	if totalWeight == 0 {
		return 100.0
	}

	return totalScore / totalWeight
}

// calculateCompositeScore 计算综合评分
func (wb *WorkloadBalancer) calculateCompositeScore(candidate AssignmentCandidate, request WorkflowAssignmentRequest) float64 {
	switch wb.Strategy {
	case StrategyRoundRobin:
		return wb.calculateRoundRobinScore(candidate)
	case StrategyLeastLoaded:
		return candidate.LoadScore
	case StrategySkillBased:
		return candidate.SkillScore
	case StrategyEfficiencyBased:
		return candidate.EfficiencyScore
	case StrategyPriorityBased:
		return wb.calculatePriorityScore(candidate, request)
	case StrategyHybrid:
		return wb.calculateHybridScore(candidate, request)
	default:
		return wb.calculateHybridScore(candidate, request)
	}
}

// calculateRoundRobinScore 计算轮询评分
func (wb *WorkloadBalancer) calculateRoundRobinScore(candidate AssignmentCandidate) float64 {
	// 轮询策略：基于最后分配时间
	if candidate.Operator.LastActivity == nil {
		return 100.0 // 从未分配过，最高优先级
	}

	timeSinceLastAssignment := time.Since(*candidate.Operator.LastActivity)
	// 时间越长，评分越高
	return float64(timeSinceLastAssignment.Minutes())
}

// calculatePriorityScore 计算优先级评分
func (wb *WorkloadBalancer) calculatePriorityScore(candidate AssignmentCandidate, request WorkflowAssignmentRequest) float64 {
	// 根据工作流优先级调整评分
	priorityMultiplier := 1.0
	switch request.Priority {
	case WorkflowPriorityLow:
		priorityMultiplier = 0.8
	case WorkflowPriorityNormal:
		priorityMultiplier = 1.0
	case WorkflowPriorityHigh:
		priorityMultiplier = 1.2
	case WorkflowPriorityUrgent:
		priorityMultiplier = 1.5
	}

	baseScore := (candidate.SkillScore + candidate.LoadScore + candidate.EfficiencyScore) / 3.0
	return baseScore * priorityMultiplier
}

// calculateHybridScore 计算混合评分
func (wb *WorkloadBalancer) calculateHybridScore(candidate AssignmentCandidate, request WorkflowAssignmentRequest) float64 {
	config := wb.Configuration

	skillWeight := config.SkillWeight
	loadWeight := config.WorkloadWeight
	efficiencyWeight := config.EfficiencyWeight

	// 确保权重总和为1
	totalWeight := skillWeight + loadWeight + efficiencyWeight
	if totalWeight == 0 {
		skillWeight, loadWeight, efficiencyWeight = 1.0/3, 1.0/3, 1.0/3
		totalWeight = 1.0
	}

	score := (candidate.SkillScore*skillWeight +
			 candidate.LoadScore*loadWeight +
			 candidate.EfficiencyScore*efficiencyWeight) / totalWeight

	// 根据紧急程度调整评分
	urgencyMultiplier := 1.0
	switch request.Urgency {
	case UrgencyHigh:
		urgencyMultiplier = 1.1
	case UrgencyCritical:
		urgencyMultiplier = 1.2
	}

	return score * urgencyMultiplier
}

// generateReasoning 生成选择理由
func (wb *WorkloadBalancer) generateReasoning(candidate AssignmentCandidate, request WorkflowAssignmentRequest) []string {
	var reasons []string

	// 技能匹配理由
	if candidate.SkillScore >= 80 {
		reasons = append(reasons, "Excellent skill match for required tasks")
	} else if candidate.SkillScore >= 60 {
		reasons = append(reasons, "Good skill match for required tasks")
	}

	// 工作负载理由
	if candidate.LoadScore >= 80 {
		reasons = append(reasons, "Low current workload, high availability")
	} else if candidate.LoadScore >= 60 {
		reasons = append(reasons, "Moderate workload, good availability")
	}

	// 效率理由
	if candidate.EfficiencyScore >= 80 {
		reasons = append(reasons, "High efficiency and performance history")
	} else if candidate.EfficiencyScore >= 60 {
		reasons = append(reasons, "Good efficiency record")
	}

	// 策略特定理由
	switch wb.Strategy {
	case StrategyRoundRobin:
		reasons = append(reasons, "Selected by round-robin rotation")
	case StrategyLeastLoaded:
		reasons = append(reasons, "Lowest current workload")
	case StrategySkillBased:
		reasons = append(reasons, "Best skill match for requirements")
	case StrategyEfficiencyBased:
		reasons = append(reasons, "Highest efficiency score")
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "Selected as available candidate")
	}

	return reasons
}

// CompleteAssignment 完成分配
func (wb *WorkloadBalancer) CompleteAssignment(workflowID string, success bool, actualTime int) error {
	assignment, exists := wb.ActiveAssignments[workflowID]
	if !exists {
		return fmt.Errorf("assignment not found for workflow: %s", workflowID)
	}

	// 更新统计
	wb.updateCompletionStatistics(assignment, success, actualTime)

	// 删除活跃分配
	delete(wb.ActiveAssignments, workflowID)

	return nil
}

// RebalanceWorkloads 重新均衡工作负载
func (wb *WorkloadBalancer) RebalanceWorkloads(operators []*Operator) error {
	if !wb.Configuration.EnableDynamicRebalancing {
		return nil // 未启用动态重新均衡
	}

	// 计算当前工作负载分布
	workloadDistribution := wb.calculateWorkloadDistribution(operators)

	// 检查是否需要重新均衡
	if !wb.needsRebalancing(workloadDistribution) {
		return nil
	}

	// 执行重新均衡逻辑
	return wb.performRebalancing(operators, workloadDistribution)
}

// calculateWorkloadDistribution 计算工作负载分布
func (wb *WorkloadBalancer) calculateWorkloadDistribution(operators []*Operator) map[string]float64 {
	distribution := make(map[string]float64)

	for _, operator := range operators {
		distribution[operator.ID] = operator.GetWorkloadPercentage()
	}

	return distribution
}

// needsRebalancing 检查是否需要重新均衡
func (wb *WorkloadBalancer) needsRebalancing(distribution map[string]float64) bool {
	if len(distribution) < 2 {
		return false
	}

	var loads []float64
	for _, load := range distribution {
		loads = append(loads, load)
	}

	sort.Float64s(loads)

	// 如果最高负载和最低负载的差异超过阈值，则需要重新均衡
	threshold := 30.0 // 30% 的差异阈值
	return loads[len(loads)-1]-loads[0] > threshold
}

// performRebalancing 执行重新均衡
func (wb *WorkloadBalancer) performRebalancing(operators []*Operator, distribution map[string]float64) error {
	// 此处实现重新均衡逻辑
	// 为了简化，这里只更新统计信息

	now := time.Now()
	wb.Statistics.RebalanceCount++
	wb.Statistics.LastRebalanceTime = &now
	wb.UpdatedAt = now

	return nil
}

// updateAssignmentStatistics 更新分配统计
func (wb *WorkloadBalancer) updateAssignmentStatistics(success bool, assignmentTime int64) {
	wb.Statistics.TotalAssignments++

	if success {
		wb.Statistics.SuccessfulAssignments++
	} else {
		wb.Statistics.FailedAssignments++
	}

	// 更新平均分配时间
	if wb.Statistics.TotalAssignments == 1 {
		wb.Statistics.AverageAssignmentTime = float64(assignmentTime)
	} else {
		wb.Statistics.AverageAssignmentTime =
			(wb.Statistics.AverageAssignmentTime*float64(wb.Statistics.TotalAssignments-1) +
			 float64(assignmentTime)) / float64(wb.Statistics.TotalAssignments)
	}

	now := time.Now()
	wb.Statistics.LastAssignmentTime = &now
}

// updateCompletionStatistics 更新完成统计
func (wb *WorkloadBalancer) updateCompletionStatistics(assignment WorkloadAssignment, success bool, actualTime int) {
	// 计算预估时间与实际时间的偏差
	estimatedTime := assignment.EstimatedTime
	if estimatedTime > 0 {
		accuracy := 1.0 - (float64(abs(actualTime-estimatedTime)) / float64(estimatedTime))
		if accuracy < 0 {
			accuracy = 0
		}
		// 更新效率评分
		wb.Statistics.EfficiencyScore = (wb.Statistics.EfficiencyScore + accuracy*100) / 2
	}
}

// abs 计算绝对值
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// GetActiveAssignmentCount 获取活跃分配数量
func (wb *WorkloadBalancer) GetActiveAssignmentCount() int {
	return len(wb.ActiveAssignments)
}

// GetOperatorAssignments 获取操作员的分配
func (wb *WorkloadBalancer) GetOperatorAssignments(operatorID string) []WorkloadAssignment {
	var assignments []WorkloadAssignment

	for _, assignment := range wb.ActiveAssignments {
		if assignment.OperatorID == operatorID {
			assignments = append(assignments, assignment)
		}
	}

	return assignments
}

// Validate 验证工作负载均衡器
func (wb *WorkloadBalancer) Validate() error {
	if wb.ID == "" {
		return fmt.Errorf("workload balancer ID is required")
	}
	if wb.Name == "" {
		return fmt.Errorf("workload balancer name is required")
	}

	// 验证权重总和
	config := wb.Configuration
	totalWeight := config.SkillWeight + config.WorkloadWeight + config.EfficiencyWeight + config.PriorityWeight
	if totalWeight > 0 && (totalWeight < 0.99 || totalWeight > 1.01) {
		return fmt.Errorf("weight sum should be approximately 1.0, got: %f", totalWeight)
	}

	// 验证阈值
	if config.MaxWorkloadThreshold <= 0 || config.MaxWorkloadThreshold > 100 {
		return fmt.Errorf("max workload threshold must be between 0 and 100")
	}

	return nil
}