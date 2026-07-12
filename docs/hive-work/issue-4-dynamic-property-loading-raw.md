# Enable dynamic loading of Bulacan properties in the application

# Investigation: Enable dynamic loading of Bulacan properties in the application

## Problem Analysis
The current implementation does not support dynamic loading of properties for the city of Bulacan. This means that any changes to the properties (like tax rates, fees, etc.) require a restart of the application to take effect. This is inefficient and can lead to downtime during property updates.

To address this issue, we need to implement a mechanism to load properties dynamically from a configuration file or database without needing to restart the application.

## Approach
We will use a configuration management library like `viper` to handle dynamic loading of properties. Viper supports reading configurations from multiple sources (e.g., JSON, YAML, environment variables) and can watch for changes in these files to reload them dynamically.

1. **Add Viper to the Project**: Integrate Viper into the project.
2. **Define Configuration Structure**: Define a struct to hold the properties for Bulacan.
3. **Load and Watch Configuration File**: Use Viper to load the configuration file and set up a watcher to reload it when changes are detected.
4. **Inject Configuration into Services**: Ensure that services use the dynamically loaded configuration.

## Files Changed
1. `go.mod`
2. `internal/config/config.go`
3. `internal/services/property_service.go`
4. `main.go`

---

### go.mod
```go
module example.com/app

go 1.18

require (
    github.com/spf13/viper v1.10.1
)
```

### internal/config/config.go
```go
// internal/config/config.go
package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type BulacanProperties struct {
	TaxRate      float64 `mapstructure:"tax_rate"`
	Fees         float64 `mapstructure:"fees"`
	UpdatePeriod time.Duration `mapstructure:"update_period"`
}

func LoadConfig(configPath string) (*BulacanProperties, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var props BulacanProperties
	if err := viper.Unmarshal(&props); err != nil {
		return nil, err
	}

	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		log.Printf("Config file changed: %s", e.Name)
		if err := viper.Unmarshal(&props); err != nil {
			log.Printf("Error reloading config: %v", err)
		}
	})

	return &props, nil
}
```

### internal/services/property_service.go
```go
// internal/services/property_service.go
package services

import (
	"fmt"
	"time"

	"example.com/app/internal/config"
)

type PropertyService struct {
	props *config.BulacanProperties
}

func NewPropertyService(props *config.BulacanProperties) *PropertyService {
	return &PropertyService{
		props: props,
	}
}

func (s *PropertyService) GetTaxRate() float64 {
	return s.props.TaxRate
}

func (s *PropertyService) GetFees() float64 {
	return s.props.Fees
}

func (s *PropertyService) UpdateProperties() error {
	// Simulate an update process that takes some time
	time.Sleep(s.props.UpdatePeriod)
	fmt.Println("Properties updated")
	return nil
}
```

### main.go
```go
package main

import (
	"log"
	"os"

	"example.com/app/internal/config"
	"example.com/app/internal/services"
)

func main() {
	configPath := "config.yaml"
	props, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	propertyService := services.NewPropertyService(props)

	// Simulate an update process
	go func() {
		for {
			time.Sleep(5 * time.Second) // Check for updates every 5 seconds
			if err := propertyService.UpdateProperties(); err != nil {
				log.Printf("Error updating properties: %v", err)
			}
		}
	}()

	select {} // Keep the application running
}
```

## Conclusion
With these changes, the application can now dynamically load and update properties for Bulacan without needing to restart. This approach ensures that any changes to the configuration are immediately reflected in the application, improving efficiency and reducing downtime.