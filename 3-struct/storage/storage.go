package storage

import (
	"dz/bin-cli/bins"
	"dz/bin-cli/file"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type FileStorage struct {
	fs    file.Reader
	path string
}
func NewFileStorage(fs file.Reader, path string) *FileStorage {
	return &FileStorage{fs: fs, path: path}
}

func (s *FileStorage) SaveJSON(path string, data *bins.BinList) error {
	if data == nil {
		return fmt.Errorf("нечего сохранять: список равен nil")
	}
	buf, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("Не удалось преобразовать в JSON: %w", err)
	}
	err = os.WriteFile(path, buf, 0644)
	if err != nil {
		return fmt.Errorf("Не удалось записать: %w", err)
	}
	return nil
}

func (s *FileStorage) ReadJSON(path string) (*bins.BinList, error) {
	if !file.IsJSONPath(path) {
		return nil, errors.New("это не json файл")
	}
	buf, err := s.fs.Read(path)
	if err != nil {
		return nil, fmt.Errorf("Не удалось прочитать файл: %w", err)
	}
	var binList bins.BinList
	err = json.Unmarshal(buf, &binList)
	if err != nil {
		return nil, fmt.Errorf("Не удалось преобразовать в JSON: %w", err)
	}
	if binList.Bins == nil {
		binList.Bins = make([]bins.Bin, 0)
	}
	return &binList, nil
}
