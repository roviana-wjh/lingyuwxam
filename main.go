package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"ly/core"
	"ly/plugins"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	manager := core.NewManager()

	must(manager.Register(plugins.NewValidatorPlugin()))
	must(manager.Register(plugins.NewUppercasePlugin()))
	must(manager.Register(plugins.NewSensitiveFilterPlugin([]string{"BADWORD", "XXX"})))

	configPath := "plugins.json"
	config, err := core.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	must(manager.ApplyConfig(config))

	go core.WatchConfig(ctx, configPath, time.Second, manager.ApplyConfig)

	fmt.Println("loaded plugins:")
	for _, info := range manager.List() {
		fmt.Printf("- %s version=%s priority=%d timeout=%dms enabled=%v\n",
			info.Name, info.Version, info.Priority, info.TimeoutMS, info.Enabled)
	}

	input := map[string]interface{}{
		"text": "hello badword plugin system",
	}

	output, err := manager.RunAll(ctx, input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("run all result:")
	fmt.Println(output)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
