package bins

import (
	"encoding/json"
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

// MarshalJSON гарантирует, что пустой список всегда пишется как [], а не null.
// type alias — новый тип без методов, иначе json.Marshal(l) ушёл бы в рекурсию.
func (l BinList) MarshalJSON() ([]byte, error) {
	type alias BinList
	if l.Bins == nil {
		l.Bins = make([]Bin, 0)
	}
	return json.Marshal(alias(l))
}

// UnmarshalJSON гарантирует, что после чтения Bins никогда не nil.
// Так {} и {"bins":null} дают пустой список, а не nil-слайс.
func (l *BinList) UnmarshalJSON(data []byte) error {
	type alias BinList
	tmp := alias(*l)
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	if tmp.Bins == nil {
		tmp.Bins = make([]Bin, 0)
	}
	*l = BinList(tmp)
	return nil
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
