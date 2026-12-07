package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrNoKey = errors.New("не задан ключ API (переменная окружения X_MASTER_KEY)")

type Config struct {
	key string
}

func NewConfig() (*Config, error) {
	raw, ok := os.LookupEnv("X_MASTER_KEY")
	if !ok {
		return nil, ErrNoKey
	}
	key := strings.TrimSpace(raw)
	if key == "" {
		return nil, fmt.Errorf("%w: значение пустое", ErrNoKey)
	}
	return &Config{key: key}, nil
}

// Key возвращает ключ для подстановки в заголовок запроса.
func (c Config) Key() string { return c.key }

// String не выводит ключ: Config можно безопасно логировать.
func (c Config) String() string { return "config.Config{key: ***}" }
