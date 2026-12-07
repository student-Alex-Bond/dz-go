package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"

	"dz/bin-cli/api"
	"dz/bin-cli/config"
	"dz/bin-cli/file"
	"dz/bin-cli/storage"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

// run собирает зависимости и выполняет работу.
// Ошибки возвращаются наверх: os.Exit в main не даёт выполниться defer.
func run() error {
	// .env не обязателен: в CI и на сервере переменные обычно заданы напрямую.
	if err := loadDotEnv(".env"); err != nil {
		return err
	}

	// composition root: единственное место, где известны конкретные реализации
	store, err := storage.NewFileStorage(file.NewLocalFS(), "bins.json")
	if err != nil {
		return err
	}

	cfg, err := config.NewConfig()
	if err != nil {
		return err
	}

	client := api.NewClient(store, cfg)

	return client.AddBin("my bin", false)
}

// loadDotEnv читает файл в окружение. Отсутствие файла — не ошибка:
// приложение должно работать и с переменными, заданными в оболочке.
func loadDotEnv(path string) error {
	if err := godotenv.Load(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("прочитать %s: %w", path, err)
	}
	return nil
}
