package store

import (
	"fmt"
)

func (s *Store) runMigrations() error {
	migrations := []string{
		s.createAtomIndexTable(),
	}

	for _, migration := range migrations {
		if _, err := s.db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

// @spec-link [[mechanic_index_schema]]
func (s *Store) createAtomIndexTable() string {
	return `CREATE TABLE IF NOT EXISTS atom_index (
		chunk_id TEXT PRIMARY KEY,
		mtime INTEGER,
		content TEXT,
		embedding BLOB,
		atom_id TEXT,
		atom_path TEXT
	)`
}
