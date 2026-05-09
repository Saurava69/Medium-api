package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type APIKey struct {
	ID        int       `json:"id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	IsActive  bool      `json:"is_active"`
	UsageCount int      `json:"usage_count"`
}

type KeyStore struct {
	db *sql.DB
}

func NewKeyStore(dbPath string) (*KeyStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	store := &KeyStore{db: db}
	if err := store.migrate(); err != nil {
		return nil, fmt.Errorf("migrating database: %w", err)
	}

	return store, nil
}

func (s *KeyStore) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS api_keys (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		expires_at DATETIME,
		is_active BOOLEAN DEFAULT 1,
		usage_count INTEGER DEFAULT 0
	)`
	_, err := s.db.Exec(query)
	return err
}

func (s *KeyStore) CreateKey(name string, expiresAt *time.Time) (*APIKey, error) {
	key, err := generateKey()
	if err != nil {
		return nil, err
	}

	result, err := s.db.Exec(
		"INSERT INTO api_keys (key, name, expires_at) VALUES (?, ?, ?)",
		key, name, expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting key: %w", err)
	}

	id, _ := result.LastInsertId()
	return &APIKey{
		ID:        int(id),
		Key:       key,
		Name:      name,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
		IsActive:  true,
	}, nil
}

func (s *KeyStore) ValidateKey(key string) bool {
	var isActive bool
	var expiresAt sql.NullTime

	err := s.db.QueryRow(
		"SELECT is_active, expires_at FROM api_keys WHERE key = ?", key,
	).Scan(&isActive, &expiresAt)

	if err != nil {
		return false
	}

	if !isActive {
		return false
	}

	if expiresAt.Valid && time.Now().After(expiresAt.Time) {
		return false
	}

	s.db.Exec("UPDATE api_keys SET usage_count = usage_count + 1 WHERE key = ?", key)
	return true
}

func (s *KeyStore) ListKeys() ([]APIKey, error) {
	rows, err := s.db.Query(
		"SELECT id, key, name, created_at, expires_at, is_active, usage_count FROM api_keys ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []APIKey
	for rows.Next() {
		var k APIKey
		var expiresAt sql.NullTime
		err := rows.Scan(&k.ID, &k.Key, &k.Name, &k.CreatedAt, &expiresAt, &k.IsActive, &k.UsageCount)
		if err != nil {
			return nil, err
		}
		if expiresAt.Valid {
			k.ExpiresAt = &expiresAt.Time
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func (s *KeyStore) RevokeKey(id int) error {
	_, err := s.db.Exec("UPDATE api_keys SET is_active = 0 WHERE id = ?", id)
	return err
}

func (s *KeyStore) DeleteKey(id int) error {
	_, err := s.db.Exec("DELETE FROM api_keys WHERE id = ?", id)
	return err
}

func (s *KeyStore) Close() error {
	return s.db.Close()
}

func generateKey() (string, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "mk_" + hex.EncodeToString(bytes), nil
}
