package storage

import (
	"io"
	"os"
	"path/filepath"
)

// Storage is an abstraction for object storage.
type Storage interface {
	Save(path string, r io.Reader) error
	Get(path string) (io.ReadCloser, error)
}

// LocalStorage stores files on the local filesystem.
type LocalStorage struct {
	Base string
}

func NewLocalStorage(base string) *LocalStorage { return &LocalStorage{Base: base} }

func (s *LocalStorage) Save(path string, r io.Reader) error {
	full := filepath.Join(s.Base, path)
	dir := filepath.Dir(full)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.Create(full)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}

func (s *LocalStorage) Get(path string) (io.ReadCloser, error) {
	full := filepath.Join(s.Base, path)
	return os.Open(full)
}
