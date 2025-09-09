package aof

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go-redis-server/internal/resp"
)

type Aof struct {
	file *os.File
	rd   *bufio.Reader
	mu   sync.Mutex
}

func NewAof(filename string) (*Aof, error) {
	var fullPath string
	if os.Getenv("ENV") == "PRD" {
		dataDir := "data"
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create data directory: %v", err)
		}
		fullPath = filepath.Join(dataDir, filename)
	} else {
		fullPath = filename
	}

	f, err := os.OpenFile(fullPath, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return nil, err
	}

	aof := &Aof{
		file: f,
		rd:   bufio.NewReader(f),
	}

	go func() {
		for {
			aof.mu.Lock()
			aof.file.Sync()
			aof.mu.Unlock()
			time.Sleep(time.Second)
		}
	}()

	return aof, nil

}

func (aof *Aof) Close() error {

	aof.mu.Lock()
	defer aof.mu.Unlock()
	return aof.file.Close()
}

func (aof *Aof) Write(value resp.Value) error {
	aof.mu.Lock()

	defer aof.mu.Unlock()

	_, err := aof.file.Write(value.Marshal())

	if err != nil {
		return err
	}

	return nil
}

func (aof *Aof) Read(fn func(value resp.Value)) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()

	respReader := resp.NewResp(aof.file)

	for {
		value, err := respReader.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return err
		}

		fn(value)
	}

	return nil
}
