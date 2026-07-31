package db

import "github.com/jmoiron/sqlx"

type ConfigStore struct {
	db *sqlx.DB
}

func NewConfigStore(db *sqlx.DB) *ConfigStore {
	return &ConfigStore{db: db}
}

func (c *ConfigStore) Get(key string) (string, error) {
	if c.db == nil {
		return "", nil
	}
	var value string
	err := c.db.Get(&value, "SELECT value FROM app_config WHERE key = $1", key)
	if err != nil {
		return "", err
	}
	return value, nil
}

func (c *ConfigStore) Set(key, value string) error {
	if c.db == nil {
		return nil
	}
	_, err := c.db.Exec(`
		INSERT INTO app_config (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = $2
	`, key, value)
	return err
}

func (c *ConfigStore) Mset(pairs map[string]string) error {
	if c.db == nil {
		return nil
	}
	for k, v := range pairs {
		if err := c.Set(k, v); err != nil {
			return err
		}
	}
	return nil
}
