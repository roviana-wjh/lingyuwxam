package plugins

import "strings"

type SensitiveFilterPlugin struct {
	words []string
}

func NewSensitiveFilterPlugin(words []string) *SensitiveFilterPlugin {
	return &SensitiveFilterPlugin{words: words}
}

func (p *SensitiveFilterPlugin) Name() string {
	return "sensitive_filter"
}

func (p *SensitiveFilterPlugin) Version() string {
	return "1.0.0"
}

func (p *SensitiveFilterPlugin) Priority() int {
	return 30
}

func (p *SensitiveFilterPlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	text, _ := data["text"].(string)
	for _, word := range p.words {
		text = strings.ReplaceAll(text, word, "***")
	}

	data["text"] = text
	return data, nil
}
