package plugins

import (
	"errors"
	"strings"
)

type ValidatorPlugin struct{}

func NewValidatorPlugin() *ValidatorPlugin {
	return &ValidatorPlugin{}
}

func (p *ValidatorPlugin) Name() string {
	return "validator"
}

func (p *ValidatorPlugin) Version() string {
	return "1.0.0"
}

func (p *ValidatorPlugin) Priority() int {
	return 10
}

func (p *ValidatorPlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	text, ok := data["text"].(string)
	if !ok {
		return nil, errors.New("field text must be string")
	}
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("field text cannot be empty")
	}

	return data, nil
}
