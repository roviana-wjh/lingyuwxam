package plugins

import "strings"

type UppercasePlugin struct{}

func NewUppercasePlugin() *UppercasePlugin {
	return &UppercasePlugin{}
}

func (p *UppercasePlugin) Name() string {
	return "uppercase"
}

func (p *UppercasePlugin) Version() string {
	return "1.0.0"
}

func (p *UppercasePlugin) Priority() int {
	return 20
}

func (p *UppercasePlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	text, _ := data["text"].(string)
	data["text"] = strings.ToUpper(text)
	return data, nil
}
