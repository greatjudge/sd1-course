package main

import (
	"fmt"
	"interface/storage/memory"
)

type Storer interface {
	Save(data string) (int, error)
	Retrieve(id int) (string, error)
}

func main() {
	storage := memory.NewStorage()

	err := saveAndPrint(storage)
	if err != nil {
		fmt.Printf("Error occured: %s\n", err.Error())
	}
}

func saveAndPrint(storage Storer) error {
	datas := []string{
		"first",
		"second",
		"third",
		"fourth",
		"fifth",
	}

	ids := make([]int, 0, len(datas))

	for _, d := range datas {
		id, err := storage.Save(d)
		if err != nil {
			return err
		}

		ids = append(ids, id)
	}

	for _, id := range ids {
		d, err := storage.Retrieve(id)
		if err != nil {
			return err
		}

		fmt.Printf("id: %d, data %s\n", id, d)
	}

	return nil
}
