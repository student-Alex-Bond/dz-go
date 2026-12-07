package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Reader interface {
	Read(path string) ([]byte, error)
}
type Writer interface {
	Write(path string, data []byte) error
}

type ReaderWrite interface {
	Reader
	Writer
}
type LocalFS struct{}

func NewLocalFS() LocalFS { return LocalFS{} }

func (LocalFS) ReadMyFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Не могу прочитать файл: %w", err)
	}
	return data, nil
}
func (LocalFS) Write(path string, data []byte) error {
	dir := filepath.Dir(path)

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("создать временный файл в %s: %w", dir, err)
	}
	tmpName := tmp.Name()

	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("записать данные в %s: %w", tmpName, err)
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("синхронизировать %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("закрыть %s: %w", tmpName, err)
	}

	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("переименовать %s в %s: %w", tmpName, path, err)
	}
	return nil
}

func IsJSONPath(path string) bool {
	return strings.EqualFold(filepath.Ext(strings.TrimSpace(path)), ".json")
}
