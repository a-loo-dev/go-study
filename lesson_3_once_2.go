package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type ConfigManager struct {
	once   sync.Once
	path   string
	config map[string]string
	err    error
}

func (cm *ConfigManager) LoadConfig() error {
	cm.once.Do(func() {
		fmt.Println("Загружаем конфигурацию из файла")
		data, err := os.ReadFile(cm.path)

		if err != nil {
			cm.err = err
			return
		}

		cm.err = json.Unmarshal(data, &cm.config)
	})

	return cm.err
}

func (cm *ConfigManager) Get(key string) string {
	err := cm.LoadConfig()

	if err != nil {
		fmt.Printf("%v", err)
		return ""
	}

	if value, ok := cm.config[key]; ok {
		return value
	}

	return ""
}

func (cm *ConfigManager) PrintConfig() {
	err := cm.LoadConfig()

	if err != nil {
		fmt.Printf("%v", err)
		return
	}

	fmt.Printf("конфиг: %v", cm.config)
}

func main() {
	configManager := &ConfigManager{
		path: "lesson_3_once_2_config.json",
	}

	keys := []string{"app_name", "port", "log_level"}

	var wg sync.WaitGroup

	for _, v := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(configManager.Get(v))
		}()
	}

	wg.Wait()

	configManager.PrintConfig()
}
