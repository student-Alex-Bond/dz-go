package main

import (
	"dz/bin-cli/api"
	"dz/bin-cli/bins"
	"dz/bin-cli/file"
	"dz/bin-cli/storage"
	"errors"
	"fmt"
	"os"
)

type Storage interface {
	ReadJSON() (*bins.BinList, error)
	SaveJSON(*bins.BinList) error
}

func main() {
	var store Storage = storage.NewFileStorage(file.NewLocalFS(), "bins.json")

	client := api.NewClient(store)
	if err := client.AddBin("my bin", false); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	list, err := store.ReadJSON()
	if errors.Is(err, os.ErrNotExist) {
		list = bins.NewBinList()
	} else if err != nil {
		fmt.Println(err)
		return
	}

	bin, err := bins.NewBin("my bin", false)
	if err != nil {
		fmt.Println(err)
		return
	}
	list.Bins = append(list.Bins, *bin)

	if err := store.SaveJSON(list); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
