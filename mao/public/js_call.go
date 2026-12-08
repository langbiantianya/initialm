//go:build js && wasm

package public

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"mao/cmd/msg"
	"mao/cmd/rules"
	"mao/cmd/template"
	"syscall/js"
)

// 定义可被JS调用的函数：处理参数并返回结果
func Add(this js.Value, args []js.Value) interface{} {
	// 检查参数数量和类型（避免panic）
	if len(args) < 2 {
		return js.ValueOf("参数不足，需要2个数字")
	}
	a := args[0].Float() // 转换JS数字为float64
	b := args[1].Float()
	return js.ValueOf(a + b) // 返回结果（转换为JS类型）
}

type genResponse struct {
	FileName string `json:"fileName,omitempty"`
	Data     string `json:"data,omitempty"`
	Error    string `json:"error,omitempty"`
}

func genResponseValue(response genResponse) js.Value {
	data, err := json.Marshal(response)
	if err != nil {
		return js.ValueOf(`{"error":"序列化生成结果失败"}`)
	}
	return js.ValueOf(string(data))
}

func normalizeData(exData msg.ExData) (map[string]any, error) {
	data := make(map[string]any)
	for key, item := range exData.Data {
		switch item.Type {
		case rules.TypeText:
			switch value := item.Value.(type) {
			case []any:
				values := make([]string, 0, len(value))
				for _, entry := range value {
					values = append(values, fmt.Sprint(entry))
				}
				data[key] = values
			case []string:
				data[key] = value
			default:
				data[key] = fmt.Sprint(value)
			}
		case rules.TypeFile:
			value, ok := item.Value.(string)
			if !ok || value == "" {
				return nil, fmt.Errorf("文件字段 %s 不能为空", key)
			}
			data[key] = value
		default:
			return nil, fmt.Errorf("字段 %s 使用未知类型 %s", key, item.Type)
		}
	}
	return data, nil
}

// GenZip 接收前端传递的 JSON 字符串，返回包含文件名和 Base64 ZIP 的 JSON。
func GenZip(this js.Value, args []js.Value) (result interface{}) {
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("GenZip panic", "异常", recovered)
			result = genResponseValue(genResponse{Error: fmt.Sprint(recovered)})
		}
	}()

	// 将data转换为字符串
	if len(args) < 1 {
		return genResponseValue(genResponse{Error: "参数不足，需要1个json字符串"})
	}
	dataStr := args[0].String()
	// 反序列化为ExData
	var exData msg.ExData
	err := json.Unmarshal([]byte(dataStr), &exData)
	if err != nil {
		slog.Error("json反序列化失败", "异常", err)
		return genResponseValue(genResponse{Error: "json反序列化失败"})
	}
	slog.Info("GenZip", "exData", exData)
	data, err := normalizeData(exData)
	if err != nil {
		return genResponseValue(genResponse{Error: err.Error()})
	}
	slog.Info("收到", "exData", exData, "data", data)
	// 使用name获取规则
	rule, err := rules.MaoRules.GetRules(exData.Name)
	if err != nil {
		slog.Error("获取规则失败", "异常", err)
		return genResponseValue(genResponse{Error: err.Error()})
	}

	render := template.NewTemplate(data, rule)
	b64Data, err := render.B64Zip()
	if err != nil {
		slog.Error("渲染失败", "异常", err)
		return genResponseValue(genResponse{Error: err.Error()})
	}
	fileName, err := render.FileName()
	if err != nil {
		slog.Error("生成文件名失败", "异常", err)
		return genResponseValue(genResponse{Error: err.Error()})
	}
	return genResponseValue(genResponse{
		FileName: fileName,
		Data:     b64Data,
	})
}
