package storage

import (
	"encoding/json"
	"errors"
	"fmt"

	"dz/bin-cli/bins"
	"dz/bin-cli/file"
)

// ErrNotJSON возвращается, если путь хранилища не .json.
var ErrNotJSON = errors.New("файл хранилища должен иметь расширение .json")

type FileStorage struct {
	fs   file.ReaderWrite
	path string
}

// NewFileStorage проверяет путь сразу: невалидный путь ловится на сборке зависимостей,
// а не при первом сохранении.
func NewFileStorage(fs file.ReaderWrite, path string) (*FileStorage, error) {
	if !file.IsJSONPath(path) {
		return nil, fmt.Errorf("%w: %s", ErrNotJSON, path)
	}
	return &FileStorage{fs: fs, path: path}, nil
}

func (s *FileStorage) SaveJSON(list *bins.BinList) error {
	if list == nil {
		return errors.New("нечего сохранять: список равен nil")
	}
	// Пустой список пишется как [], а не null — это гарантирует BinList.MarshalJSON.
	buf, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("сериализовать список: %w", err)
	}
	if err := s.fs.Write(s.path, buf); err != nil {
		return fmt.Errorf("сохранить %s: %w", s.path, err)
	}
	return nil
}

func (s *FileStorage) ReadJSON() (*bins.BinList, error) {
	buf, err := s.fs.Read(s.path)
	if err != nil {
		return nil, err // file.Read уже добавил путь и %w, второй слой не нужен
	}

	var list bins.BinList
	// Bins после разбора не бывает nil — гарантия BinList.UnmarshalJSON.
	if err := json.Unmarshal(buf, &list); err != nil {
		return nil, fmt.Errorf("разобрать %s как JSON: %w", s.path, err)
	}
	return &list, nil
}
