package storage

import (
	"context"
	"errors"
	"example.com/archiveweave/internal/domain"
	"testing"
	"time"
)

func TestListHonorsCanceledContext(t *testing.T) {
	store := NewMemoryStore()
	value := domain.Artifact{ID: "one", Title: "One", Summary: "A sufficiently detailed record", Source: "Box", Year: 1931, Tags: []domain.Tag{{Name: "maps"}}, Status: domain.Draft}
	if err := store.Save(context.Background(), value); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

// 取消信号必须贯穿存储层：已撤销的请求不应返回 nil 错误继续整理档案。
func TestJSONStoreHonorsCanceledContext(t *testing.T) {
	store := NewJSONStore(t.TempDir() + "/archive.json")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("list: expected context.Canceled, got %v", err)
	}
	if _, err := store.Get(ctx, "missing"); !errors.Is(err, context.Canceled) {
		t.Fatalf("get: expected context.Canceled, got %v", err)
	}
}

// 首个请求加载磁盘期间，等待的请求应在客户端撤销时尽快返回，而非阻塞到加载结束。
func TestJSONStoreEnsureLoadedUnblocksOnCancel(t *testing.T) {
	store := NewJSONStore(t.TempDir() + "/archive.json")
	// 模拟首个请求正在加载：loadDone 已设置但尚未关闭，等待方进入 select。
	store.loadMu.Lock()
	store.loadDone = make(chan struct{})
	store.loadMu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// 延迟撤销请求，确保 ensureLoaded 先进入等待分支，再验证它能尽快返回。
	time.AfterFunc(10*time.Millisecond, cancel)
	if err := store.ensureLoaded(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
