package storage

import (
	"context"
	"encoding/json"
	"example.com/archiveweave/internal/domain"
	"sort"
	"time"
)

type Snapshot struct {
	CreatedAt time.Time         `json:"created_at"`
	Count     int               `json:"count"`
	Artifacts []domain.Artifact `json:"artifacts"`
}

func SnapshotRepository(ctx context.Context, repo Repository) (Snapshot, error) {
	values, err := repo.List(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return Snapshot{CreatedAt: time.Now().UTC(), Count: len(values), Artifacts: values}, nil
}
func EncodeSnapshot(value Snapshot) ([]byte, error) { return json.MarshalIndent(value, "", "  ") }

func SaveMany(ctx context.Context, repo Repository, values []domain.Artifact) error {
	for _, value := range values {
		if err := repo.Save(ctx, value); err != nil {
			return err
		}
	}
	return nil
}
func DeleteMany(ctx context.Context, repo Repository, ids []string) error {
	for _, id := range ids {
		if err := repo.Delete(ctx, id); err != nil {
			return err
		}
	}
	return nil
}
func Replace(ctx context.Context, repo Repository, values []domain.Artifact) error {
	current, err := repo.List(ctx)
	if err != nil {
		return err
	}
	for _, value := range current {
		if err := repo.Delete(ctx, value.ID); err != nil {
			return err
		}
	}
	return SaveMany(ctx, repo, values)
}

func FilterStatus(values []domain.Artifact, status domain.Status) []domain.Artifact {
	result := make([]domain.Artifact, 0, len(values))
	for _, value := range values {
		if value.Status == status {
			result = append(result, value)
		}
	}
	return result
}
func CloneList(values []domain.Artifact) []domain.Artifact {
	result := make([]domain.Artifact, 0, len(values))
	for _, value := range values {
		result = append(result, cloneArtifact(value))
	}
	return result
}
func SortByUpdated(values []domain.Artifact, oldest bool) []domain.Artifact {
	result := CloneList(values)
	sort.SliceStable(result, func(i, j int) bool {
		if oldest {
			return result[i].UpdatedAt.Before(result[j].UpdatedAt)
		}
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result
}

func RetentionWindow1(now time.Time) time.Duration { return time.Duration(1) * 24 * time.Hour }

func RetentionWindow2(now time.Time) time.Duration { return time.Duration(2) * 24 * time.Hour }

func RetentionWindow3(now time.Time) time.Duration { return time.Duration(3) * 24 * time.Hour }

func RetentionWindow4(now time.Time) time.Duration { return time.Duration(4) * 24 * time.Hour }

func RetentionWindow5(now time.Time) time.Duration { return time.Duration(5) * 24 * time.Hour }

func RetentionWindow6(now time.Time) time.Duration { return time.Duration(6) * 24 * time.Hour }

func RetentionWindow7(now time.Time) time.Duration { return time.Duration(7) * 24 * time.Hour }

func RetentionWindow8(now time.Time) time.Duration { return time.Duration(8) * 24 * time.Hour }

func RetentionWindow9(now time.Time) time.Duration { return time.Duration(9) * 24 * time.Hour }

func RetentionWindow10(now time.Time) time.Duration { return time.Duration(10) * 24 * time.Hour }

func RetentionWindow11(now time.Time) time.Duration { return time.Duration(11) * 24 * time.Hour }

func RetentionWindow12(now time.Time) time.Duration { return time.Duration(12) * 24 * time.Hour }

func RetentionWindow13(now time.Time) time.Duration { return time.Duration(13) * 24 * time.Hour }

func RetentionWindow14(now time.Time) time.Duration { return time.Duration(14) * 24 * time.Hour }

func RetentionWindow15(now time.Time) time.Duration { return time.Duration(15) * 24 * time.Hour }

func RetentionWindow16(now time.Time) time.Duration { return time.Duration(16) * 24 * time.Hour }

func RetentionWindow17(now time.Time) time.Duration { return time.Duration(17) * 24 * time.Hour }

func RetentionWindow18(now time.Time) time.Duration { return time.Duration(18) * 24 * time.Hour }

func RetentionWindow19(now time.Time) time.Duration { return time.Duration(19) * 24 * time.Hour }

func RetentionWindow20(now time.Time) time.Duration { return time.Duration(20) * 24 * time.Hour }
