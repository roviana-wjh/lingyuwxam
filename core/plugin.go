package core

type Plugin interface {
	Name() string
	Version() string
	Priority() int
	Run(data map[string]interface{}) (map[string]interface{}, error)
}

type PluginInfo struct {
	Name      string
	Version   string
	Priority  int
	Enabled   bool
	TimeoutMS int
}
