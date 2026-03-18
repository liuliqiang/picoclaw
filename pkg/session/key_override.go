package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// KeyOverrideStore maintains a persistent mapping from base session keys to
// active session keys. When a user sends /new, a new active key (with a
// timestamp suffix) is generated so that subsequent messages use a fresh
// session while the old session data is preserved.
type KeyOverrideStore struct {
	mu       sync.RWMutex
	overrides map[string]string // baseKey → activeKey
	storage   string            // directory for persistence
}

// NewKeyOverrideStore creates a new store, loading any persisted overrides
// from the given storage directory.
func NewKeyOverrideStore(storage string) *KeyOverrideStore {
	s := &KeyOverrideStore{
		overrides: make(map[string]string),
		storage:   storage,
	}
	if storage != "" {
		s.load()
	}
	return s
}

// Resolve returns the active session key for the given base key.
// If no override exists, the base key is returned unchanged.
func (s *KeyOverrideStore) Resolve(baseKey string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if active, ok := s.overrides[baseKey]; ok {
		return active
	}
	return baseKey
}

// Renew generates a new active key by appending a timestamp to the base key,
// stores the mapping, and persists it to disk.
func (s *KeyOverrideStore) Renew(baseKey string) string {
	newKey := baseKey + ":" + time.Now().Format("20060102150405")

	s.mu.Lock()
	s.overrides[baseKey] = newKey
	s.mu.Unlock()

	s.save()
	return newKey
}

// SetOverride explicitly sets the active key for a base key.
// Used by /switch session to select an existing session.
func (s *KeyOverrideStore) SetOverride(baseKey, activeKey string) {
	s.mu.Lock()
	s.overrides[baseKey] = activeKey
	s.mu.Unlock()

	s.save()
}

// ListSessionKeys scans the storage directory and returns all session keys
// that share the given base key prefix. The base key itself (without suffix)
// is always included if a session file exists for it.
func (s *KeyOverrideStore) ListSessionKeys(baseKey string) []string {
	if s.storage == "" {
		return nil
	}

	basePrefix := sanitizeFilename(baseKey)
	files, err := os.ReadDir(s.storage)
	if err != nil {
		return nil
	}

	var keys []string
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		// Match .json and .jsonl session files
		ext := filepath.Ext(name)
		if ext != ".json" && ext != ".jsonl" {
			continue
		}
		// Skip metadata and override files
		if strings.HasSuffix(name, ".meta.json") || name == "session_overrides.json" {
			continue
		}
		stem := strings.TrimSuffix(name, ext)
		if stem == basePrefix || strings.HasPrefix(stem, basePrefix+"_") {
			// Reconstruct the session key from filename (reverse sanitize: _ back to :)
			key := strings.ReplaceAll(stem, "_", ":")
			keys = append(keys, key)
		}
	}
	return keys
}

func (s *KeyOverrideStore) filePath() string {
	return filepath.Join(s.storage, "session_overrides.json")
}

func (s *KeyOverrideStore) load() {
	data, err := os.ReadFile(s.filePath())
	if err != nil {
		return
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return
	}
	s.overrides = m
}

func (s *KeyOverrideStore) save() {
	if s.storage == "" {
		return
	}

	s.mu.RLock()
	data, err := json.MarshalIndent(s.overrides, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return
	}

	_ = os.MkdirAll(s.storage, 0o700)
	tmpFile, err := os.CreateTemp(s.storage, "override-*.tmp")
	if err != nil {
		return
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpPath) // no-op if rename succeeded
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return
	}
	_ = tmpFile.Close()
	_ = os.Rename(tmpPath, s.filePath())
}
