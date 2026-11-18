package inventory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/StrangerKLG/poweripscanner/internal/model"
)

type Store struct{ Directory string }

func (s Store) Save(snapshot model.Snapshot) (string, error) {
	if s.Directory == "" {
		s.Directory = "data"
	}
	if err := os.MkdirAll(s.Directory, 0o750); err != nil {
		return "", err
	}
	path := filepath.Join(s.Directory, snapshot.ID+".json")
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o640); err != nil {
		return "", err
	}
	return path, nil
}

func Load(path string) (model.Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Snapshot{}, err
	}
	var snapshot model.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return model.Snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	return snapshot, nil
}
