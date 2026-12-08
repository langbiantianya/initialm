package rules

type Rules interface {
	GetAllRules() []RuleData
	// 模板名称
	GetRules(string) (RuleData, error)
	AddRules(name string, rule RuleData)
}

type RuleData struct {
	// Version 是规则格式版本，当前固定为 1。
	Version int    `json:"version"`
	Name    string `json:"name"`
	// Group 是前端选择器中的模板分组
	Group string `json:"group"`
	// 忽略json中的fileName字段,不带文件扩展名的文件名
	FileName string `json:"-"`
	// OutputName 是下载文件名模板，例如 {{.ProjectName}}.zip
	OutputName string `json:"outputName"`
	// Components 是前端表单组件定义
	Components []Component `json:"components"`
	// 变量替换规则（对应 JSON 中的 "variable" 字段）
	Variable []VariableRule `json:"variable"`
	// 路径/文件名替换（对应 JSON 中的 "path" 字段）
	Path []PathRule `json:"path"`
	// 动态文件根据表单中的列表逐项渲染（对应 JSON 中的 "dynamicFiles" 字段）
	DynamicFiles []DynamicFileRule `json:"dynamicFiles,omitempty"`
}

// type Type string
type Type string

const (
	TypeText      Type = "text"
	TypeFile      Type = "file"
	TypeGenerated Type = "generated"
)

// Component 描述一个前端表单组件。
type Component struct {
	Label    string       `json:"label"`
	Tips     string       `json:"tips"`
	Type     string       `json:"type"`
	Key      string       `json:"key"`
	Validate ValidateRule `json:"validate"`
	Options  []Option     `json:"options"`
	When     []Condition  `json:"when"`
}

type ValidateRule struct {
	Required      bool           `json:"required"`
	ValidatorExpr *ValidatorRule `json:"validatorExpr"`
}

type ValidatorRule struct {
	Type    string `json:"type"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type Option struct {
	Label    string      `json:"label"`
	Value    string      `json:"value"`
	Default  bool        `json:"default"`
	Required bool        `json:"required"`
	When     []Condition `json:"when"`
}

// Condition 根据其他表单字段的值控制组件或选项是否可见。
type Condition struct {
	Key    string   `json:"key"`
	Equals []string `json:"equals"`
}

// VariableRule 单个文件的变量替换规则
type VariableRule struct {
	FilePath string `json:"filePath"` // 目标文件路径
	Key      string `json:"key"`      // 变量键名
	Type     Type   `json:"type"`     // 变量类型
}

// Substitution 单个变量的替换详情
type Substitution struct {
	Key string `json:"key"` // 变量键名
}

// PathRule 路径/文件名替换规则
type PathRule struct {
	Source     string   `json:"source"`               // 原始路径/文件名片段
	Target     string   `json:"target"`               // 固定替换值
	ValueKey   string   `json:"valueKey,omitempty"`   // 使用表单值替换 Source
	WhenKey    string   `json:"whenKey,omitempty"`    // 可选条件字段
	WhenValues []string `json:"whenValues,omitempty"` // 条件字段的允许值
}

// DynamicFileRule 根据表单列表逐项渲染并生成文件。
type DynamicFileRule struct {
	Template     string `json:"template"`
	ItemsKey     string `json:"itemsKey"`
	PathTemplate string `json:"pathTemplate"`
}
