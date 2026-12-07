package main

import (
	"fmt"
	"os"

	"dz/bin-cli/api"
	"dz/bin-cli/file"
	"dz/bin-cli/storage"
)

func main() {
	// composition root: единственное место, где известны конкретные реализации
	store, err := storage.NewFileStorage(file.NewLocalFS(), "bins.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}

	client := api.NewClient(store)

	if err := client.AddBin("my bin", false); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}
