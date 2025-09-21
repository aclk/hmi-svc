package handlers

import (
	"github.com/gin-gonic/gin"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// ToolHandler 工具管理接口处理器
type ToolHandler struct {
	logger types.Logger
}

// NewToolHandler 创建工具管理处理器
func NewToolHandler(logger types.Logger) *ToolHandler {
	return &ToolHandler{
		logger: logger,
	}
}

// RegisterRoutes 注册路由
func (h *ToolHandler) RegisterRoutes(group types.RouteGroup) {
	// 工具管理相关
	tools := group.Group("/tools")
	{
		tools.GET("/list", h.ToolsList)         // 获取工具列表
		tools.POST("/borrow", h.ToolBorrow)     // 借用工具
		tools.POST("/return", h.ToolReturn)     // 归还工具
		tools.GET("/history", h.ToolHistory)    // 借用历史
	}
}

// 工具相关数据结构

type Tool struct {
	ID             int    `json:"id"`
	GoodsCode      string `json:"goodsCode"`
	Description    string `json:"description"`
	Sub1           string `json:"sub1"`
	Sub2           string `json:"sub2"`
	MaterialStatus string `json:"materialStatus"`
	PackageType    string `json:"packageType"`
	BorrowedUser   string `json:"borrowedUser"`
	BorrowDate     string `json:"borrowDate"`
	DueDate        string `json:"dueDate"`
	ReturnDate     string `json:"returnDate"`
	Quantity       int    `json:"quantity"`
	Status         string `json:"status"` // available, borrowed, returned, overdue
}

type ToolListResponse struct {
	Tools []Tool `json:"tools"`
	Total int    `json:"total"`
}

type ToolBorrowRequest struct {
	GoodsCode    string `json:"goodsCode" binding:"required"`
	BorrowedUser string `json:"borrowedUser" binding:"required"`
	DueDate      string `json:"dueDate" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required"`
	Remark       string `json:"remark"`
}

type ToolReturnRequest struct {
	GoodsCode  string `json:"goodsCode" binding:"required"`
	ReturnDate string `json:"returnDate" binding:"required"`
	Quantity   int    `json:"quantity" binding:"required"`
	Remark     string `json:"remark"`
}

type ToolHistoryResponse struct {
	History []ToolOperation `json:"history"`
	Total   int             `json:"total"`
}

type ToolOperation struct {
	ID           int    `json:"id"`
	GoodsCode    string `json:"goodsCode"`
	Description  string `json:"description"`
	Operation    string `json:"operation"` // borrow, return
	BorrowedUser string `json:"borrowedUser"`
	Quantity     int    `json:"quantity"`
	OperateDate  string `json:"operateDate"`
	DueDate      string `json:"dueDate"`
	ReturnDate   string `json:"returnDate"`
	Remark       string `json:"remark"`
	Status       string `json:"status"`
}

// 工具管理接口实现

func (h *ToolHandler) ToolsList(c *gin.Context) {
	h.logger.Info("Get tools list")

	// 模拟工具数据
	tools := []Tool{
		{
			ID:             1,
			GoodsCode:      "TOOL001",
			Description:    "精密螺丝刀套装",
			Sub1:           "T001",
			Sub2:           "SET",
			MaterialStatus: "良好",
			PackageType:    "工具盒",
			BorrowedUser:   "张三",
			BorrowDate:     "2024-01-15",
			DueDate:        "2024-01-22",
			ReturnDate:     "",
			Quantity:       1,
			Status:         "borrowed",
		},
		{
			ID:             2,
			GoodsCode:      "TOOL002",
			Description:    "数字万用表",
			Sub1:           "T002",
			Sub2:           "DMM",
			MaterialStatus: "良好",
			PackageType:    "防护盒",
			BorrowedUser:   "",
			BorrowDate:     "",
			DueDate:        "",
			ReturnDate:     "",
			Quantity:       2,
			Status:         "available",
		},
		{
			ID:             3,
			GoodsCode:      "TOOL003",
			Description:    "激光测距仪",
			Sub1:           "T003",
			Sub2:           "LASER",
			MaterialStatus: "良好",
			PackageType:    "便携包",
			BorrowedUser:   "李四",
			BorrowDate:     "2024-01-10",
			DueDate:        "2024-01-20",
			ReturnDate:     "",
			Quantity:       1,
			Status:         "overdue",
		},
		{
			ID:             4,
			GoodsCode:      "TOOL004",
			Description:    "热风枪",
			Sub1:           "T004",
			Sub2:           "HOT",
			MaterialStatus: "良好",
			PackageType:    "工具箱",
			BorrowedUser:   "王五",
			BorrowDate:     "2024-01-18",
			DueDate:        "2024-01-25",
			ReturnDate:     "2024-01-24",
			Quantity:       1,
			Status:         "returned",
		},
	}

	response.Success(c, ToolListResponse{
		Tools: tools,
		Total: len(tools),
	})
}

func (h *ToolHandler) ToolBorrow(c *gin.Context) {
	var req ToolBorrowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Borrow tool", map[string]interface{}{
		"goodsCode":    req.GoodsCode,
		"borrowedUser": req.BorrowedUser,
		"dueDate":      req.DueDate,
		"quantity":     req.Quantity,
		"remark":       req.Remark,
	})

	// 模拟借用工具
	response.Success(c, gin.H{
		"status":       "success",
		"message":      "Tool borrowed successfully",
		"goodsCode":    req.GoodsCode,
		"borrowedUser": req.BorrowedUser,
		"quantity":     req.Quantity,
		"dueDate":      req.DueDate,
	})
}

func (h *ToolHandler) ToolReturn(c *gin.Context) {
	var req ToolReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Return tool", map[string]interface{}{
		"goodsCode":  req.GoodsCode,
		"returnDate": req.ReturnDate,
		"quantity":   req.Quantity,
		"remark":     req.Remark,
	})

	// 模拟归还工具
	response.Success(c, gin.H{
		"status":     "success",
		"message":    "Tool returned successfully",
		"goodsCode":  req.GoodsCode,
		"quantity":   req.Quantity,
		"returnDate": req.ReturnDate,
	})
}

func (h *ToolHandler) ToolHistory(c *gin.Context) {
	h.logger.Info("Get tool history")

	// 模拟历史记录数据
	history := []ToolOperation{
		{
			ID:           1,
			GoodsCode:    "TOOL001",
			Description:  "精密螺丝刀套装",
			Operation:    "borrow",
			BorrowedUser: "张三",
			Quantity:     1,
			OperateDate:  "2024-01-15",
			DueDate:      "2024-01-22",
			ReturnDate:   "",
			Remark:       "维修设备使用",
			Status:       "borrowed",
		},
		{
			ID:           2,
			GoodsCode:    "TOOL004",
			Description:  "热风枪",
			Operation:    "return",
			BorrowedUser: "王五",
			Quantity:     1,
			OperateDate:  "2024-01-24",
			DueDate:      "2024-01-25",
			ReturnDate:   "2024-01-24",
			Remark:       "按时归还",
			Status:       "returned",
		},
		{
			ID:           3,
			GoodsCode:    "TOOL003",
			Description:  "激光测距仪",
			Operation:    "borrow",
			BorrowedUser: "李四",
			Quantity:     1,
			OperateDate:  "2024-01-10",
			DueDate:      "2024-01-20",
			ReturnDate:   "",
			Remark:       "测量工作",
			Status:       "overdue",
		},
	}

	response.Success(c, ToolHistoryResponse{
		History: history,
		Total:   len(history),
	})
}

// Health 健康检查
func (h *ToolHandler) Health() error {
	return nil
}