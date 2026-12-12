package sqlite

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{
		db: db,
	}
}

func (s *Storage) Save(data string) (int, error) {
	const q = `
		INSERT INTO data (value) 
		VALUES (?) 
		RETURNING id
	`

	var id int

	err := s.db.QueryRow(q, data).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Storage) Retrieve(id int) (string, error) {
	const q = `
		SELECT 
			d.value
		FROM data d
		WHERE d.id = ? 
	`

	var data string

	err := s.db.QueryRow(q, id).Scan(&data)
	if err != nil {
		return "", err
	}

	return data, nil
}
