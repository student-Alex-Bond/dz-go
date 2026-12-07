package api

import (
	"errors"
	"io/fs"

	"dz/bin-cli/bins"
)

// Store — локальное хранилище списка бинов.
type Store interface {
	ReadJSON() (*bins.BinList, error)
	SaveJSON(*bins.BinList) error
}

type KeyProvider interface {
	Key() string
}

type Service struct {
	store Store
	key   KeyProvider
}

func NewClient(s Store, key KeyProvider) *Service {
	return &Service{store: s, key: key}
}

func (c Service) AddBin(name string, private bool) error {
	list, err := c.store.ReadJSON()
	if errors.Is(err, fs.ErrNotExist) {
		list = bins.NewBinList()
	} else if err != nil {
		return err
	}
	bin, err := bins.NewBin(name, private)
	if err != nil {
		return err
	}
	list.Bins = append(list.Bins, *bin)
	return c.store.SaveJSON(list)
}
