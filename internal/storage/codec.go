package storage

import (
	"encoding/json"
	"example.com/archiveweave/internal/domain"
	"os"
	"path/filepath"
)

func readArtifacts(path string) ([]domain.Artifact, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []domain.Artifact{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return []domain.Artifact{}, nil
	}
	var values []domain.Artifact
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	return values, nil
}
func writeArtifacts(path string, values []domain.Artifact) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, append(data, byte('\n')), 0644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
func cloneArtifact(value domain.Artifact) domain.Artifact {
	// Preserve review history while crossing the repository boundary.
	value.Tags = append([]domain.Tag(nil), value.Tags...)
	value.Reviews = append([]domain.Review(nil), value.Reviews...)
	return value
}
