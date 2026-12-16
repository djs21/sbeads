package backend

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"sbeads/internal/types"
)

// SetMemory inserts or updates a durable project memory.
func (s *StorageImpl) SetMemory(key, value string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("memory key cannot be empty")
	}
	now := time.Now().Format(time.RFC3339)
	_, err := s.db.Exec(`INSERT INTO memories (key, value, created_at, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now, now)
	return err
}

// GetMemory returns the memory for key, or nil when the key does not exist.
func (s *StorageImpl) GetMemory(key string) (*types.Memory, error) {
	var m types.Memory
	var created, updated string
	err := s.db.QueryRow("SELECT key, value, created_at, updated_at FROM memories WHERE key = ?", key).
		Scan(&m.Key, &m.Value, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if t, err := time.Parse(time.RFC3339, created); err == nil {
		m.CreatedAt = t
	}
	if t, err := time.Parse(time.RFC3339, updated); err == nil {
		m.UpdatedAt = t
	}
	return &m, nil
}

// ListMemories returns all project memories ordered by key.
func (s *StorageImpl) ListMemories() ([]types.Memory, error) {
	rows, err := s.db.Query("SELECT key, value, created_at, updated_at FROM memories ORDER BY key ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var memories []types.Memory
	for rows.Next() {
		var m types.Memory
		var created, updated string
		if err := rows.Scan(&m.Key, &m.Value, &created, &updated); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, created); err == nil {
			m.CreatedAt = t
		}
		if t, err := time.Parse(time.RFC3339, updated); err == nil {
			m.UpdatedAt = t
		}
		memories = append(memories, m)
	}
	return memories, rows.Err()
}

// DeleteMemory removes a project memory; missing keys return an error.
func (s *StorageImpl) DeleteMemory(key string) error {
	res, err := s.db.Exec("DELETE FROM memories WHERE key = ?", key)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("memory not found: %s", key)
	}
	return nil
}
