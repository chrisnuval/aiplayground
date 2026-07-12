# Add DEFAULT_CITIES to environment variables

# Investigation: Add DEFAULT_CITIES to environment variables

## Problem Analysis

The existing codebase does not have a mechanism to specify default cities through environment variables. This is problematic because it makes the application less flexible and harder to configure for different environments (e.g., development, testing, production). By adding `DEFAULT_CITIES` as an environment variable, we can easily switch between different sets of cities without modifying the code.

## Approach

1. **Identify the configuration file**: Determine where the list of default cities is currently defined.
2. **Modify the configuration file**: Update the configuration to read from the environment variable if it exists.
3. **Update the documentation**: Add a note about the new environment variable and its usage.

### Specific Lines/Variables

- In `internal/config/config.go`, we will add a new field for `DEFAULT_CITIES`.
- We will modify the `Load` function to read from the environment variable.
- Update the `README.md` to include information about the new environment variable.

## Files Changed

1. `internal/config/config.go`
2. `README.md`

---

### internal/config/config.go

```go
package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration values.
type Config struct {
	AppName    string   `mapstructure:"APP_NAME"`
	Port       int      `mapstructure:"PORT"`
	DefaultCities []string `mapstructure:"DEFAULT_CITIES"`
}

// Load reads the configuration from environment variables and files.
func Load() (*Config, error) {
	viper.SetEnvPrefix("APP")
	viper.AutomaticEnv()

	// Bind environment variables
	viper.BindEnv("APP_NAME", "APP_NAME")
	viper.BindEnv("PORT", "PORT")
	viper.BindEnv("DEFAULT_CITIES", "DEFAULT_CITIES")

	// Set default values
	viper.SetDefault("APP_NAME", "HiveApp")
	viper.SetDefault("PORT", 8080)
	viper.SetDefault("DEFAULT_CITIES", []string{"New York", "Los Angeles"})

	// Read configuration from files if present
	viper.AddConfigPath(".")
	viper.AddConfigPath("/etc/hiveapp/")
	viper.SetConfigName("config")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshalling config: %w", err)
	}

	// Parse DEFAULT_CITIES from comma-separated string
	cfg.DefaultCities = strings.Split(viper.GetString("DEFAULT_CITIES"), ",")

	return &cfg, nil
}
```

### README.md

```markdown
# HiveApp Configuration

## Environment Variables

The following environment variables can be used to configure the application:

- `APP_NAME`: The name of the application (default: `HiveApp`).
- `PORT`: The port on which the server will listen (default: `8080`).
- `DEFAULT_CITIES`: A comma-separated list of default cities (default: `New York,Los Angeles`).

## Usage

To start the application with custom default cities, set the environment variable:

```sh
export APP_DEFAULT_CITIES="Tokyo,Singapore"
go run main.go
```

This will configure the application to use Tokyo and Singapore as the default cities.
```

---

With these changes, the application can now be configured using environment variables, making it more flexible and easier to manage across different environments.