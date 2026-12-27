package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStoreAddUpdateDeletePersists(t *testing.T) {
	path := t.TempDir() + "/uses.json"
	store, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.Add(Item{Kind: KindAI, Name: "TestAI", Icon: "github", Purpose: "测试用途", Description: "测试", Tags: []string{" agent ", "agent", ""}})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || len(created.Tags) != 1 || created.Icon != "github" || created.Purpose != "测试用途" {
		t.Fatalf("unexpected created item: %+v", created)
	}

	name := "TestAI Pro"
	highlight := true
	updated, err := store.Update("TestAI", ItemPatch{Name: &name, Highlight: &highlight})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != name || !updated.Highlight {
		t.Fatalf("unexpected updated item: %+v", updated)
	}

	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if idx := reloaded.findIndexLocked("", name); idx < 0 {
		t.Fatal("updated item was not persisted")
	}
	if _, err := reloaded.Delete(name); err != nil {
		t.Fatal(err)
	}
	for _, item := range reloaded.data.Items {
		if item.Name == name {
			t.Fatal("item still exists after delete")
		}
	}
}

func TestMCPAuthenticatedToolCall(t *testing.T) {
	store, err := NewStore(t.TempDir() + "/uses.json")
	if err != nil {
		t.Fatal(err)
	}
	handler := mcpHandler(store)
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"add_product","arguments":{"kind":"subscription","name":"Example","description":"测试订阅","icon":"github","purpose":"测试用途"}}}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Result struct {
			StructuredContent Item `json:"structuredContent"`
		} `json:"result"`
		Error *rpcError `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error != nil {
		t.Fatalf("rpc error: %+v", resp.Error)
	}
	if resp.Result.StructuredContent.Name != "Example" || resp.Result.StructuredContent.Icon != "github" || resp.Result.StructuredContent.Purpose != "测试用途" {
		t.Fatalf("unexpected response: %s", rec.Body.String())
	}
}
