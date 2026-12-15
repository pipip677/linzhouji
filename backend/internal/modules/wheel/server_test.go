package wheel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/storage"
)

func TestWheelHTTPOnExistingDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.Migrate(ctx, db, nil); err != nil {
		t.Fatal(err)
	}
	authService := auth.NewService(auth.NewStore(db), nil, "wheel-test-key", time.Hour, true)
	owner, err := authService.DevLogin(ctx, "小王")
	if err != nil {
		t.Fatal(err)
	}
	other, err := authService.DevLogin(ctx, "小李")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mod := New(db)
	if err := storage.Migrate(ctx, db, []modules.Module{mod}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mod.RegisterRoutes(mux)
	authService = auth.NewService(auth.NewStore(db), nil, "wheel-test-key", time.Hour, true)
	handler := auth.NewServer(authService).Middleware(mux)

	const itemsPath = "/v1/wheel/items"
	call := func(method, path, token, body string, status int, out any) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: status %d, want %d; body=%s", method, path, rec.Code, status, rec.Body.String())
		}
		if out != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Body.String()
	}

	call(http.MethodGet, itemsPath, "", "", http.StatusUnauthorized, nil)
	var initial itemsResponse
	call(http.MethodGet, itemsPath, owner.Token, "", http.StatusOK, &initial)
	if len(initial.Items) != len(defaultLabels) || initial.Items[0].Label != "羊肉面" {
		t.Fatalf("unexpected defaults: %+v", initial.Items)
	}
	var added addItemResponse
	call(http.MethodPost, itemsPath, owner.Token, `{"label":"  牛肉饼  "}`, http.StatusCreated, &added)
	if added.Item.Label != "牛肉饼" || added.Item.Source != sourceCustom || added.Item.ID == 0 {
		t.Fatalf("unexpected custom item: %+v", added.Item)
	}
	call(http.MethodPost, itemsPath, owner.Token, `{"label":"牛肉饼"}`, http.StatusBadRequest, nil)
	call(http.MethodPost, itemsPath, owner.Token, `{"label":"牛肉饼"} {}`, http.StatusBadRequest, nil)
	itemPath := fmt.Sprintf("%s/%d", itemsPath, added.Item.ID)
	call(http.MethodDelete, itemPath, other.Token, "", http.StatusNotFound, nil)

	var otherItems, current itemsResponse
	call(http.MethodGet, itemsPath, other.Token, "", http.StatusOK, &otherItems)
	call(http.MethodGet, itemsPath, owner.Token, "", http.StatusOK, &current)
	if len(otherItems.Items) != len(defaultLabels) || len(current.Items) != len(defaultLabels)+1 ||
		current.Items[len(defaultLabels)] != added.Item {
		t.Fatalf("lists must remain separate: owner=%+v other=%+v", current.Items, otherItems.Items)
	}

	for _, item := range current.Items {
		call(http.MethodDelete, fmt.Sprintf("%s/%d", itemsPath, item.ID), owner.Token, "", http.StatusNoContent, nil)
	}
	if body := call(http.MethodGet, itemsPath, owner.Token, "", http.StatusOK, nil); strings.TrimSpace(body) != `{"items":[]}` {
		t.Fatalf("empty list must stay empty: %s", body)
	}
	var restored itemsResponse
	call(http.MethodPost, itemsPath+"/reset", owner.Token, "", http.StatusOK, &restored)
	if len(restored.Items) != len(defaultLabels) || restored.Items[0].ID <= added.Item.ID {
		t.Fatalf("unexpected reset response: %+v", restored.Items)
	}
	call(http.MethodDelete, itemPath, owner.Token, "", http.StatusNotFound, nil)
}
