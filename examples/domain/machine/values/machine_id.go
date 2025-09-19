package values

import (
	"fmt"
	"regexp"
	"strings"

	"go-backend/internal/shared/types"
)

// MachineID 机器ID值对象
type MachineID struct {
	value string
}

// NewMachineID 创建机器ID
func NewMachineID(value string) (MachineID, error) {
	id := MachineID{value: strings.TrimSpace(value)}
	if err := id.Validate(); err != nil {
		return MachineID{}, err
	}
	return id, nil
}

// MustMachineID 创建机器ID（会panic）
func MustMachineID(value string) MachineID {
	id, err := NewMachineID(value)
	if err != nil {
		panic(err)
	}
	return id
}

// Validate 验证机器ID
func (id MachineID) Validate() error {
	if id.value == "" {
		return fmt.Errorf("machine ID cannot be empty")
	}

	if len(id.value) < 3 || len(id.value) > 20 {
		return fmt.Errorf("machine ID must be between 3 and 20 characters")
	}

	// 验证格式：字母开头，可包含字母、数字、连字符
	matched, _ := regexp.MatchString(`^[A-Z][A-Z0-9-]*$`, id.value)
	if !matched {
		return fmt.Errorf("machine ID must start with a letter and contain only uppercase letters, numbers, and hyphens")
	}

	return nil
}

// Value 获取值
func (id MachineID) Value() string {
	return id.value
}

// String 字符串表示
func (id MachineID) String() string {
	return id.value
}

// Equals 比较相等性
func (id MachineID) Equals(other types.ValueObject) bool {
	if otherID, ok := other.(MachineID); ok {
		return id.value == otherID.value
	}
	return false
}

// IsEmpty 检查是否为空
func (id MachineID) IsEmpty() bool {
	return id.value == ""
}

// MarshalJSON JSON序列化
func (id MachineID) MarshalJSON() ([]byte, error) {
	return []byte(`"` + id.value + `"`), nil
}

// UnmarshalJSON JSON反序列化
func (id *MachineID) UnmarshalJSON(data []byte) error {
	value := strings.Trim(string(data), `"`)
	newID, err := NewMachineID(value)
	if err != nil {
		return err
	}
	*id = newID
	return nil
}