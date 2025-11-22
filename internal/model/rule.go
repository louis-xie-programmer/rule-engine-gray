package model

// GrayStrategy 灰度策略配置
type GrayStrategy struct {
    Type       string   `json:"type"`               // 策略类型，如"percentage"表示按百分比灰度
    Percentage int      `json:"percentage"`         // 百分比值，用于控制灰度范围 (0-100)
    RegionList []string `json:"region_list,omitempty"` // 区域列表，可选字段
}

// Action 规则触发的动作
type Action struct {
    Type   string                 `json:"type"`   // 动作类型，如"call_webhook"
    Params map[string]interface{} `json:"params"` // 动作参数
}

// Rule 规则定义结构体
type Rule struct {
    ID             string       `json:"id"`              // 规则唯一标识符
    Version        string       `json:"version"`         // 规则版本号
    Enabled        bool         `json:"enabled"`         // 规则是否启用
    Condition      string       `json:"condition"`       // 规则条件表达式（CEL格式）
    Action         Action       `json:"action"`          // 规则匹配后执行的动作
    Strategy       GrayStrategy `json:"strategy"`        // 灰度发布策略
    LimitPerSecond int          `json:"limit_per_second,omitempty"` // 每秒限制次数，可选字段
}