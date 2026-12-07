package api

import "dz/bin-cli/bins"

type Store interface {
	ReadJSON() (*bins.BinList, error)
	SaveJSON(*bins.BinList) error
}

type Client struct{ store Store }

func NewClient(s Store) *Client { return &Client{store: s} }
