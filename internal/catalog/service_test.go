package catalog

import (
	"context"
	"errors"
	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/storage"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	value, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []string{"History"}})
	if err != nil {
		t.Fatal(err)
	}
	value, err = service.Submit(context.Background(), value.ID)
	if err != nil || value.Status != domain.PendingReview {
		t.Fatalf("submit: %v %#v", err, value)
	}
	value, err = service.Review(context.Background(), value.ID, "approve", "reviewer", "")
	if err != nil || value.Status != domain.Approved {
		t.Fatalf("review: %v %#v", err, value)
	}
	result, err := service.List(context.Background(), Query{})
	if err != nil || len(result) != 1 {
		t.Fatalf("list: %v %#v", err, result)
	}
}
func TestReturnNeedsNote(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	v, _ := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []string{"History"}})
	v, _ = service.Submit(context.Background(), v.ID)
	if _, err := service.Review(context.Background(), v.ID, "return", "reviewer", ""); err == nil {
		t.Fatal("expected note error")
	}
}

// 检索与导出链路必须响应请求取消，已撤销的请求应尽快结束而非继续整理档案。
func TestSearchExportHonorsCanceledContext(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	if _, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []string{"History"}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := service.List(ctx, Query{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("list: expected context.Canceled, got %v", err)
	}
	if _, err := service.Export(ctx, Query{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("export: expected context.Canceled, got %v", err)
	}
}

// slowRepo 让 Get 阻塞到客户端取消请求后才返回，用于验证导出链路在取回档案后仍会响应取消。
type slowRepo struct {
	storage.Repository
}

func (s slowRepo) Get(ctx context.Context, id string) (domain.Artifact, error) {
	value, err := s.Repository.Get(ctx, id)
	if err != nil {
		return domain.Artifact{}, err
	}
	// 等待客户端撤销请求，模拟整理档案耗时较长。
	<-ctx.Done()
	return value, ctx.Err()
}

// ExportArtifact 取回档案后必须复查取消，避免继续序列化并写回已断开的请求。
func TestExportArtifactHonorsCancellationAfterGet(t *testing.T) {
	backing := storage.NewMemoryStore()
	service := NewService(slowRepo{Repository: backing})
	value := domain.Artifact{ID: "approved", Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []domain.Tag{{Name: "history"}}, Status: domain.Approved}
	if err := backing.Save(context.Background(), value); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// 延迟撤销请求，确保档案先被取回，再验证导出链路在取回后仍会响应取消。
	time.AfterFunc(10*time.Millisecond, cancel)
	if _, err := service.ExportArtifact(ctx, value.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
