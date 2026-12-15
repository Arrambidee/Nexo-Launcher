package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Store keeps the signed-in session on disk, encrypted for the current Windows user.
type Store struct{ Path string }

// Load reads the saved session (nil when signed out).
func (s Store) Load() (*Session, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := unprotect(b)
	if err != nil {
		return nil, errors.New("saved sign-in could not be read: sign in again")
	}
	var sess Session
	if err := json.Unmarshal(plain, &sess); err != nil {
		return nil, errors.New("saved sign-in is damaged: sign in again")
	}
	return &sess, nil
}

// Save writes the session (encrypted).
func (s Store) Save(sess *Session) error {
	plain, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	enc, err := protect(plain)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, enc, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

// Clear signs out.
func (s Store) Clear() error {
	err := os.Remove(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
