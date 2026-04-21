package prompts

// Prompts 定义所有可用的提示词模板
var Prompts = map[string]string{
	"ppt": PPTAssistant,
}

// GetPrompt 根据 key 获取提示词，如果不存在返回空字符串
func GetPrompt(key string) string {
	if prompt, ok := Prompts[key]; ok {
		return prompt
	}
	return ""
}
