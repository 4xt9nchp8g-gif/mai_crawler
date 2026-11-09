// config.go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Config struct {
	Timeout time.Duration
	Workers int
}

var (
	cfgInstance *Config
	once        sync.Once
)

func GetConfig() *Config {
	once.Do(func() {
		fmt.Println("[Config] Ленивая загрузка конфигурации инициализирована...")
		cfgInstance = &Config{
			Timeout: 500 * time.Millisecond,
			Workers: 4,
		}
	})
	return cfgInstance
}
