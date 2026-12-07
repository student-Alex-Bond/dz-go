package bins

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Bin struct {
	Id        string    `json:"id"`
	Private   bool      `json:"private"`
	CreatedAt time.Time `json:"created_at"`
	Name      string    `json:"name"`
}

type BinList struct {
	Bins []Bin `json:"bins"`
}

func NewBin(name string, private bool) (*Bin, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("имя не может быть пустым")
	}
	return &Bin{
		Id:        uuid.New().String(),
		Private:   private,
		CreatedAt: time.Now().UTC(),
		Name:      name,
	}, nil
}

func NewBinList() *BinList {
	return &BinList{
		Bins: make([]Bin, 0),
	}
}
