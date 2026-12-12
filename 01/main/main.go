package main

import (
	"database/sql"
	"fmt"
	"log"

	"interface/storage/sqlite"

	_ "modernc.org/sqlite"
)

type Storer interface {
	Save(data string) (int, error)
	Retrieve(id int) (string, error)
}

func main() {
	// storage := memory.NewStorage()

	db, err := sql.Open("sqlite", "app.db")
	if err != nil {
		log.Fatal(err)
	}

	storage, err := initSqliteStorage(db)
	if err != nil {
		log.Fatal(err)
	}

	err = saveAndPrint(storage)
	if err != nil {
		fmt.Printf("Error occured: %s\n", err.Error())
	}
}

func initSqliteStorage(db *sql.DB) (*sqlite.Storage, error) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS data (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		return nil, err
	}

	return sqlite.NewStorage(db), nil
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
