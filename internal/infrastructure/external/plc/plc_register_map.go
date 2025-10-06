package plc

import (
	"context"
	"fmt"
	"strconv"

	"go-backend/internal/domain/plc/repository"
	"go-backend/internal/shared/types"
)

// PLCRegisterMap PLC寄存器映射表，使用数据库中的machine_point数据
type PLCRegisterMap struct {
	logger               types.Logger
	machinePointRepo     repository.MachinePointRepository
	registerDescriptions map[string]string // 缓存寄存器描述，格式: "M62" -> "复位(公共)"
}

// NewPLCRegisterMap 创建PLC寄存器映射表
func NewPLCRegisterMap(logger types.Logger, machinePointRepo repository.MachinePointRepository) *PLCRegisterMap {
	return &PLCRegisterMap{
		logger:               logger,
		machinePointRepo:     machinePointRepo,
		registerDescriptions: make(map[string]string),
	}
}

// InitializeDescriptions 初始化寄存器描述缓存
func (rm *PLCRegisterMap) InitializeDescriptions(ctx context.Context) error {
	machinePoints, err := rm.machinePointRepo.FindEnabledPoints(ctx)
	if err != nil {
		return fmt.Errorf("加载PLC点位配置失败: %w", err)
	}

	for _, point := range machinePoints {
		if point.PlcDataArea != "" && point.PlcAddress != "" {
			key := point.PlcDataArea + point.PlcAddress
			if point.Description != "" {
				rm.registerDescriptions[key] = point.Description
			} else {
				rm.registerDescriptions[key] = point.TagName
			}
		}
	}

	rm.logger.Info(fmt.Sprintf("已加载 %d 个PLC寄存器描述", len(rm.registerDescriptions)))
	return nil
}

// GetRegisterDescription 获取寄存器的业务描述
func (rm *PLCRegisterMap) GetRegisterDescription(ctx context.Context, plcDataArea string, address uint16) string {
	addressStr := strconv.FormatUint(uint64(address), 10)
	key := plcDataArea + addressStr

	// 先从缓存获取
	if description, exists := rm.registerDescriptions[key]; exists {
		return description
	}

	// 缓存中没有，尝试从数据库查询
	description, err := rm.machinePointRepo.GetRegisterDescription(ctx, plcDataArea, address)
	if err != nil {
		rm.logger.Error(fmt.Sprintf("查询寄存器描述失败: %v", err))
		return fmt.Sprintf("%s%d - 未知寄存器", plcDataArea, address)
	}

	// 更新缓存
	rm.registerDescriptions[key] = description
	return description
}

// LogRegisterOperation 记录寄存器操作日志，提供业务上下文
func (rm *PLCRegisterMap) LogRegisterOperation(ctx context.Context, operation string, plcDataArea string, address uint16, quantity uint16, data []uint16, businessContext string) {
	description := rm.GetRegisterDescription(ctx, plcDataArea, address)

	if quantity == 1 {
		// 单个寄存器操作
		var valueInfo string
		if len(data) > 0 {
			valueInfo = fmt.Sprintf("，值: %d", data[0])
		}
		rm.logger.Info(fmt.Sprintf("PLC %s: %s%s [%s]", operation, description, valueInfo, businessContext))
	} else {
		// 多个寄存器操作
		endAddress := address + quantity - 1
		endDescription := rm.GetRegisterDescription(ctx, plcDataArea, endAddress)

		var valueInfo string
		if len(data) > 0 {
			valueInfo = fmt.Sprintf("，值: %v", data)
		}
		rm.logger.Info(fmt.Sprintf("PLC %s: %s 到 %s (共%d个寄存器)%s [%s]",
			operation, description, endDescription, quantity, valueInfo, businessContext))
	}
}

// GetOperationContext 根据寄存器地址和操作类型获取业务上下文
func (rm *PLCRegisterMap) GetOperationContext(ctx context.Context, plcDataArea string, address uint16, operation string) string {
	addressStr := strconv.FormatUint(uint64(address), 10)

	// 根据地址范围判断业务模块
	switch {
	case address >= 60 && address <= 69:
		return "系统控制操作"
	case address >= 190 && address <= 220:
		return "速度监控"
	case address >= 250 && address <= 280:
		return "位置监控"
	case address >= 300 && address <= 340:
		return "错误状态"
	case address >= 1250 && address <= 1300:
		return "出料口1控制"
	case address >= 1370 && address <= 1450:
		return "出料口2控制"
	case address >= 32520 && address <= 32530:
		return "托盘配置"
	case address >= 54000 && address <= 55000:
		return "任务控制"
	default:
		// 尝试从标签名判断
		if machinePoint, err := rm.machinePointRepo.FindByPlcAddress(ctx, plcDataArea, addressStr, 0); err == nil && machinePoint != nil {
			tagName := machinePoint.TagName
			switch {
			case len(tagName) > 7 && tagName[:7] == "HMI_bRe":
				return "复位操作"
			case len(tagName) > 9 && tagName[:9] == "HMI_bMove":
				return "定位操作"
			case len(tagName) > 8 && tagName[:8] == "HMI_rAct":
				return "状态读取"
			case len(tagName) > 4 && tagName[:4] == "tray":
				return "托盘操作"
			case len(tagName) > 5 && tagName[:5] == "error":
				return "错误处理"
			default:
				return "常规PLC操作"
			}
		}
		return "常规PLC操作"
	}
}

// GetCommandDescription 获取命令描述
func (rm *PLCRegisterMap) GetCommandDescription(cmdType PLCCommandType) string {
	descriptions := map[PLCCommandType]string{
		PLCCmdTrayMove:         "托盘移动控制 - 控制托盘在立体货柜中的移动",
		PLCCmdTrayStop:         "托盘停止 - 立即停止托盘移动",
		PLCCmdTrayToExit:       "托盘到出口 - 将指定托盘移动到出货口",
		PLCCmdTrayToStorage:    "托盘入库 - 将托盘移动到指定存储位置",
		PLCCmdTrayPosition:     "托盘定位查询 - 获取托盘当前位置信息",
		PLCCmdMaterialBoxPick:  "料盒拾取 - 堆垛机拾取指定料盒",
		PLCCmdMaterialBoxPlace: "料盒放置 - 堆垛机将料盒放置到指定位置",
		PLCCmdMaterialBoxMove:  "料盒移动 - 料盒在托盘间的移动操作",
		PLCCmdAssembleBoxes:    "料盒组装 - 多个料盒的自动组装作业",
		PLCCmdDisassembleBoxes: "料盒拆装 - 将组装料盒拆分",
		PLCCmdLaserCalibrate:   "激光校准 - 激光定位系统校准",
		PLCCmdLaserPosition:    "激光定位 - 使用激光进行精确定位",
		PLCCmdLaserScan:        "激光扫描 - 激光系统扫描作业",
		PLCCmdLEDDisplay:       "LED显示 - 控制LED屏幕显示内容",
		PLCCmdLEDScroll:        "LED滚动 - LED屏幕滚动显示模式",
		PLCCmdLEDFixed:         "LED固定显示 - LED屏幕固定内容显示",
		PLCCmdLEDClear:         "LED清屏 - 清空LED屏幕显示",
		PLCCmdGratingMeasure:   "光栅测量 - 使用光栅测量托盘/料盒尺寸",
		PLCCmdGratingCalibrate: "光栅校准 - 光栅测量系统校准",
		PLCCmdSystemStatus:     "系统状态查询 - 获取VLM系统整体状态",
		PLCCmdEmergencyStop:    "紧急停止 - 系统紧急停止所有操作",
		PLCCmdSystemReset:      "系统复位 - VLM系统软复位",
		PLCCmdHeartbeat:        "心跳检测 - 系统通信心跳保持",
	}

	if desc, exists := descriptions[cmdType]; exists {
		return desc
	}
	return "未知命令类型"
}

// ValidateRegisterAccess 验证寄存器访问权限（基于数据库中的machine_point配置）
func (rm *PLCRegisterMap) ValidateRegisterAccess(ctx context.Context, plcDataArea string, address uint16, operation string) error {
	addressStr := strconv.FormatUint(uint64(address), 10)

	machinePoint, err := rm.machinePointRepo.FindByPlcAddress(ctx, plcDataArea, addressStr, 0)
	if err != nil {
		return fmt.Errorf("查询寄存器配置失败: %w", err)
	}

	if machinePoint == nil {
		rm.logger.Warn(fmt.Sprintf("未配置的寄存器地址: %s%d", plcDataArea, address))
		// 对于未配置的寄存器，允许访问但记录警告
		return nil
	}

	if !machinePoint.IsEnabled() {
		return fmt.Errorf("寄存器 %s (%s%d) 已被禁用", machinePoint.TagName, plcDataArea, address)
	}

	// 这里可以根据tag_type或其他字段进一步验证访问权限
	// 目前允许所有启用的寄存器进行读写操作

	return nil
}