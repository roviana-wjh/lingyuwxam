package core

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Manager struct {
	mu        sync.RWMutex
	plugins   map[string]Plugin
	enabled   map[string]bool
	priority  map[string]int
	timeoutMS map[string]int
}

func NewManager() *Manager {
	return &Manager{
		plugins:   make(map[string]Plugin),
		enabled:   make(map[string]bool),
		priority:  make(map[string]int),
		timeoutMS: make(map[string]int),
	}
}

func (m *Manager) Register(p Plugin) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := p.Name()
	if _, exists := m.plugins[name]; exists {
		return fmt.Errorf("plugin %s already registered", name)
	}

	m.plugins[name] = p
	m.enabled[name] = true
	m.priority[name] = p.Priority()
	m.timeoutMS[name] = 1000
	return nil
}

func (m *Manager) Enable(name string) error {
	return m.setEnabled(name, true)
}

func (m *Manager) Disable(name string) error {
	return m.setEnabled(name, false)
}

func (m *Manager) ApplyConfig(config Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, item := range config.Plugins {
		if _, exists := m.plugins[item.Name]; !exists {
			return fmt.Errorf("plugin %s not found", item.Name)
		}

		m.enabled[item.Name] = item.Enabled
		m.priority[item.Name] = item.Priority
		if item.TimeoutMS > 0 {
			m.timeoutMS[item.Name] = item.TimeoutMS
		}
	}

	return nil
}

func (m *Manager) List() []PluginInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]PluginInfo, 0, len(m.plugins))
	for name, p := range m.plugins {
		result = append(result, PluginInfo{
			Name:      name,
			Version:   p.Version(),
			Priority:  m.priority[name],
			Enabled:   m.enabled[name],
			TimeoutMS: m.timeoutMS[name],
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Priority < result[j].Priority
	})

	return result
}

func (m *Manager) Run(ctx context.Context, name string, data map[string]interface{}) (map[string]interface{}, error) {
	m.mu.RLock()
	p, exists := m.plugins[name]
	enabled := m.enabled[name]
	timeoutMS := m.timeoutMS[name]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	if !enabled {
		return nil, fmt.Errorf("plugin %s is disabled", name)
	}

	result, err := runWithTimeout(ctx, p, data, timeoutMS)
	if err != nil {
		return nil, fmt.Errorf("plugin %s failed: %w", name, err)
	}

	return result, nil
}

func (m *Manager) RunAll(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
	activePlugins := m.activePlugins()
	current := data

	for _, item := range activePlugins {
		next, err := runWithTimeout(ctx, item.plugin, current, item.timeoutMS)
		if err != nil {
			return nil, fmt.Errorf("plugin %s failed: %w", item.plugin.Name(), err)
		}
		current = next
	}

	return current, nil
}

func (m *Manager) setEnabled(name string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.plugins[name]; !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	m.enabled[name] = enabled
	return nil
}

func (m *Manager) activePlugins() []registeredPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]registeredPlugin, 0, len(m.plugins))
	for name, p := range m.plugins {
		if m.enabled[name] {
			result = append(result, registeredPlugin{
				plugin:    p,
				priority:  m.priority[name],
				timeoutMS: m.timeoutMS[name],
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].priority < result[j].priority
	})

	return result
}

func runWithTimeout(ctx context.Context, p Plugin, data map[string]interface{}, timeoutMS int) (map[string]interface{}, error) {
	if timeoutMS <= 0 {
		return p.Run(data)
	}

	pluginCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
	defer cancel()

	type result struct {
		data map[string]interface{}
		err  error
	}

	ch := make(chan result, 1)
	go func() {
		data, err := p.Run(data)
		ch <- result{data: data, err: err}
	}()

	select {
	case <-pluginCtx.Done():
		return nil, pluginCtx.Err()
	case result := <-ch:
		return result.data, result.err
	}
}

type registeredPlugin struct {
	plugin    Plugin
	priority  int
	timeoutMS int
}
