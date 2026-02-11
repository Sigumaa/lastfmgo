package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrInvalidConfig = errors.New("invalid cli config")

type Config struct {
	AppName      string
	APIKey       string
	SharedSecret string
	RegisteredTo string
	User         string
}

func Load(dotEnvPath string, userOverride string, environ []string) (Config, error) {
	if strings.TrimSpace(dotEnvPath) == "" {
		return Config{}, fmt.Errorf(".env path is required: %w", ErrInvalidConfig)
	}

	envValues, err := loadDotEnvFile(dotEnvPath)
	if err != nil {
		return Config{}, fmt.Errorf("load .env file: %w", err)
	}
	mergeEnviron(envValues, environ)

	appName, err := requiredValue(envValues, "APP_NAME")
	if err != nil {
		return Config{}, err
	}
	apiKey, err := requiredValue(envValues, "API_KEY")
	if err != nil {
		return Config{}, err
	}
	sharedSecret, err := requiredValue(envValues, "SHARED_SECRET")
	if err != nil {
		return Config{}, err
	}
	registeredTo, err := requiredValue(envValues, "REGISTERED_TO")
	if err != nil {
		return Config{}, err
	}
	user, err := resolveUser(userOverride, registeredTo)
	if err != nil {
		return Config{}, err
	}

	return Config{
		AppName:      appName,
		APIKey:       apiKey,
		SharedSecret: sharedSecret,
		RegisteredTo: registeredTo,
		User:         user,
	}, nil
}

func loadDotEnvFile(path string) (map[string]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read .env file: %w", err)
	}

	values := map[string]string{}
	lines := strings.Split(string(content), "\n")
	for index, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			return nil, fmt.Errorf("invalid .env line %d: %w", index+1, ErrInvalidConfig)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("empty key on line %d: %w", index+1, ErrInvalidConfig)
		}

		values[key] = stripQuotes(strings.TrimSpace(value))
	}

	return values, nil
}

func stripQuotes(value string) string {
	if len(value) < 2 {
		return value
	}
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		return value[1 : len(value)-1]
	}
	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		return value[1 : len(value)-1]
	}
	return value
}

func mergeEnviron(values map[string]string, environ []string) {
	for _, pair := range environ {
		key, value, found := strings.Cut(pair, "=")
		if !found || key == "" {
			continue
		}
		values[key] = value
	}
}

func requiredValue(values map[string]string, key string) (string, error) {
	value, exists := values[key]
	if !exists || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("environment variable %s is required: %w", key, ErrInvalidConfig)
	}
	return strings.TrimSpace(value), nil
}

func resolveUser(userOverride, registeredTo string) (string, error) {
	if strings.TrimSpace(userOverride) != "" {
		return strings.TrimSpace(userOverride), nil
	}
	if strings.TrimSpace(registeredTo) == "" {
		return "", fmt.Errorf("environment variable REGISTERED_TO is required: %w", ErrInvalidConfig)
	}
	return strings.TrimSpace(registeredTo), nil
}
