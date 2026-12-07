package api

import (
	"dz/bin-cli/bins"
	"errors"
	"os"
)

type Store interface {
	ReadJSON() (*bins.BinList, error)
	SaveJSON(*bins.BinList) error
}

type Client struct{ store Store }

func NewClient(s Store) *Client { return &Client{store: s} }

func (c Client) AddBin(name string, private bool) error {
  list, err := c.store.ReadJSON()
  if errors.Is(err, os.ErrNotExist) {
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
