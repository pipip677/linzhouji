package wheel

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/storage"
)

func TestServiceConcurrentAddsRespectLimit(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mod := New(db)
	if err := storage.Migrate(ctx, db, []modules.Module{mod}); err != nil {
		t.Fatal(err)
	}
	user, err := auth.NewStore(db).CreateTemp(ctx, "新用户")
	if err != nil {
		t.Fatal(err)
	}
	svc := mod.(*module).server.service

	results := make(chan error, maxItems)
	var workers sync.WaitGroup
	for i := 0; i < maxItems; i++ {
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			_, err := svc.add(ctx, user.ID, fmt.Sprintf("自定义 %d", index))
			results <- err
		}(i)
	}
	workers.Wait()
	close(results)

	added := 0
	for err := range results {
		switch {
		case err == nil:
			added++
		case errors.Is(err, errItemLimit):
		default:
			t.Fatal(err)
		}
	}
	items, err := svc.list(ctx, user.ID)
	if err != nil || added != maxItems-len(defaultLabels) || len(items) != maxItems {
		t.Fatalf("added=%d total=%d err=%v", added, len(items), err)
	}
	for i, label := range defaultLabels {
		if items[i].Label != label || items[i].Source != sourceDefault {
			t.Fatalf("seeded items = %+v", items[:len(defaultLabels)])
		}
	}
}
