package services

import glancedb "github.com/CoraCodeDev/glance/db"

func configVal(store *glancedb.ConfigStore, key, fallback string) string {
	if store == nil {
		return fallback
	}
	val, err := store.Get(key)
	if err != nil || val == "" {
		return fallback
	}
	return val
}
