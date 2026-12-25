package main

import (
	"database/sql"
	"fmt"
	"log"

	"interface/storage/memory"
	"interface/storage/sqlite"

	"github.com/ilyakaznacheev/cleanenv"
	_ "modernc.org/sqlite"
)

const (
	MemoryDBType = "memory"
	SQLiteDBType = "sqlite"
)

type Config struct {
	SQLiteDBPath string `yaml:"sqlite_db_path" env-default:"app.db"`
	DBType       string `yaml:"db_type" env-default:"memory"`
}

type Storer interface {
	Save(data string) (int, error)
	Retrieve(id int) (string, error)
}

func main() {
	var cfg Config
	if err := cleanenv.ReadConfig("config.yaml", &cfg); err != nil {
		log.Fatal(err)
	}

	var storage Storer

	if cfg.DBType == SQLiteDBType {
		db, err := sql.Open("sqlite", cfg.SQLiteDBPath)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()

		storage, err = initSqliteStorage(db)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		storage = memory.NewStorage()
	}

	err := saveAndPrint(storage)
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
