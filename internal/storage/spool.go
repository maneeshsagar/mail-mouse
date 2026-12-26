// Package storage provides the Day 5 local spool.
package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
)

// Spool stores one complete envelope and raw message in each committed record.
type Spool struct {
	dir string
}

func OpenSpool(dir string) (*Spool, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("spool requires a private directory")
	}
	if err := syncDirectory(filepath.Dir(dir)); err != nil {
		return nil, fmt.Errorf("sync spool parent: %w", err)
	}
	return &Spool{dir: dir}, nil
}

func (s *Spool) Save(ctx context.Context, delivery session.Delivery) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	record := struct {
		Envelope session.Envelope `json:"envelope"`
		Raw      string           `json:"raw"`
		Received string           `json:"received,omitempty"`
	}{Envelope: delivery.Envelope, Raw: string(delivery.Raw), Received: delivery.Received}

	file, err := os.CreateTemp(s.dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(record)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	id := strings.TrimPrefix(filepath.Base(file.Name()), ".pending-")
	final := filepath.Join(s.dir, "message-"+id+".json")
	if err := os.Link(file.Name(), final); err != nil {
		return err
	}
	if err := syncDirectory(s.dir); err != nil {
		return errors.Join(err, os.Remove(final))
	}
	return nil
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}
