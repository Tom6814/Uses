package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpTextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type mcpToolResult struct {
	Content           []mcpTextContent `json:"content"`
	StructuredContent interface{}      `json:"structuredContent,omitempty"`
	IsError           bool             `json:"isError,omitempty"`
}

func mcpHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprint(w, ": uses mcp stream\n\n")
			return
		}
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req rpcRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeRPC(w, nil, nil, &rpcError{Code: -32700, Message: "invalid JSON-RPC payload"})
			return
		}
		if req.JSONRPC != "2.0" || req.Method == "" {
			writeRPC(w, rawID(req.ID), nil, &rpcError{Code: -32600, Message: "invalid JSON-RPC request"})
			return
		}

		notification := len(req.ID) == 0
		var result interface{}
		var rpcErr *rpcError

		switch req.Method {
		case "initialize":
			result = map[string]interface{}{
				"protocolVersion": "2025-03-26",
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{"listChanged": false},
				},
				"serverInfo": map[string]interface{}{
					"name":    "silver-uses",
					"version": version,
				},
				"instructions": "Manage Silver's public products-in-use, services, subscriptions, and devices inventory. Prefer concise Chinese purpose text saying what Silver uses each item for; set icon to a Simple Icons slug or image URL when known. Use add_product for new items, update_product for corrections, and list_products before deleting anything.",
			}
		case "ping":
			result = map[string]interface{}{}
		case "notifications/initialized":
			result = nil
		case "tools/list":
			result = map[string]interface{}{"tools": mcpTools()}
		case "tools/call":
			result, rpcErr = callMCPTool(store, req.Params)
		default:
			rpcErr = &rpcError{Code: -32601, Message: "method not found"}
		}

		if notification {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeRPC(w, rawID(req.ID), result, rpcErr)
	}
}

func rawID(raw json.RawMessage) interface{} {
	if len(raw) == 0 {
		return nil
	}
	var id interface{}
	if err := json.Unmarshal(raw, &id); err != nil {
		return nil
	}
	return id
}

func writeRPC(w http.ResponseWriter, id interface{}, result interface{}, rpcErr *rpcError) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	resp := rpcResponse{JSONRPC: "2.0", ID: id}
	if rpcErr != nil {
		resp.Error = rpcErr
	} else {
		resp.Result = result
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func mcpTools() []map[string]interface{} {
	itemProps := func(required bool) map[string]interface{} {
		props := map[string]interface{}{
			"kind":        schemaString("Item collection", []string{"ai", "service", "subscription", "hardware"}),
			"name":        map[string]interface{}{"type": "string", "description": "Display name, for example Go, Devin, ChatGPT"},
			"icon":        map[string]interface{}{"type": "string", "description": "Optional icon: a Simple Icons slug such as github/claude, a root-relative /icons/... path, an absolute image URL, or one short text/emoji fallback"},
			"tagline":     map[string]interface{}{"type": "string", "description": "Short editorial one-liner saying what it is"},
			"purpose":     map[string]interface{}{"type": "string", "description": "Concrete purpose: what Silver uses it for, concise Chinese preferred"},
			"description": map[string]interface{}{"type": "string", "description": "One or two sentences of optional extra context"},
			"url":         map[string]interface{}{"type": "string", "description": "Official absolute http(s) URL"},
			"tags":        map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "At most 12 short tags"},
			"status":      map[string]interface{}{"type": "string", "description": "Usage state such as daily, regular, active, trial, paused"},
			"since":       map[string]interface{}{"type": "string", "description": "Optional usage or billing-period start date; use ISO YYYY-MM-DD for subscription progress"},
			"price":       map[string]interface{}{"type": "string", "description": "Optional visible price or plan name, especially for subscriptions"},
			"renewal":     map[string]interface{}{"type": "string", "description": "Optional renewal or expiry date; use ISO YYYY-MM-DD to power the subscription wall progress bar"},
			"highlight":   map[string]interface{}{"type": "boolean", "description": "Feature this item visually"},
			"draft":       map[string]interface{}{"type": "boolean", "description": "Hide from the public page while keeping it in data"},
			"order":       map[string]interface{}{"type": "integer", "description": "Higher values sort earlier within a section"},
		}
		if !required {
			props["selector"] = map[string]interface{}{"type": "string", "description": "Existing item ID or exact display name"}
		}
		return props
	}
	objectSchema := func(required []string, props map[string]interface{}) map[string]interface{} {
		schema := map[string]interface{}{"type": "object", "properties": props, "additionalProperties": false}
		if len(required) > 0 {
			schema["required"] = required
		}
		return schema
	}
	addProps := itemProps(true)
	updateProps := itemProps(false)

	return []map[string]interface{}{
		{
			"name":        "list_products",
			"description": "List the public or draft products, services, subscriptions, and devices currently stored on this site.",
			"inputSchema": objectSchema(nil, map[string]interface{}{
				"kind":          schemaString("Optional collection filter", []string{"ai", "service", "subscription", "hardware"}),
				"include_draft": map[string]interface{}{"type": "boolean", "description": "Include hidden draft items"},
			}),
		},
		{
			"name":        "add_product",
			"description": "Add an AI product, subscription, service, or device to Silver's uses inventory.",
			"inputSchema": objectSchema([]string{"kind", "name", "purpose"}, addProps),
		},
		{
			"name":        "update_product",
			"description": "Update fields on an existing item by ID or exact name. Use list_products first if unsure.",
			"inputSchema": objectSchema([]string{"selector"}, updateProps),
		},
		{
			"name":        "remove_product",
			"description": "Remove an item by ID or exact name. Prefer update_product with draft=true when removal is uncertain.",
			"inputSchema": objectSchema([]string{"selector"}, map[string]interface{}{
				"selector": map[string]interface{}{"type": "string", "description": "Existing item ID or exact display name"},
			}),
		},
		{
			"name":        "set_profile",
			"description": "Update the public owner profile shown at the top of the uses page.",
			"inputSchema": objectSchema([]string{"name", "title", "bio"}, map[string]interface{}{
				"name":     map[string]interface{}{"type": "string"},
				"title":    map[string]interface{}{"type": "string"},
				"bio":      map[string]interface{}{"type": "string"},
				"location": map[string]interface{}{"type": "string"},
				"url":      map[string]interface{}{"type": "string"},
			}),
		},
	}
}

func schemaString(desc string, enum []string) map[string]interface{} {
	m := map[string]interface{}{"type": "string", "description": desc}
	if enum != nil {
		m["enum"] = enum
	}
	return m
}

func callMCPTool(store *Store, raw json.RawMessage) (interface{}, *rpcError) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments,omitempty"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{Code: -32602, Message: "invalid tools/call params"}
	}
	if len(params.Arguments) == 0 {
		params.Arguments = []byte(`{}`)
	}

	switch params.Name {
	case "list_products":
		var args struct {
			Kind         string `json:"kind,omitempty"`
			IncludeDraft bool   `json:"include_draft,omitempty"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return nil, invalidParams(err)
		}
		data := store.Snapshot()
		items := make([]Item, 0, len(data.Items))
		for _, item := range data.Items {
			if args.Kind != "" && item.Kind != args.Kind {
				continue
			}
			if item.Draft && !args.IncludeDraft {
				continue
			}
			items = append(items, item)
		}
		return toolJSON(fmt.Sprintf("Found %d items.", len(items)), map[string]interface{}{"items": items, "updatedAt": data.UpdatedAt}), nil

	case "add_product":
		var item Item
		if err := json.Unmarshal(params.Arguments, &item); err != nil {
			return nil, invalidParams(err)
		}
		created, err := store.Add(item)
		if err != nil {
			return toolError(err.Error()), nil
		}
		return toolJSON("Added "+created.Name+".", created), nil

	case "update_product":
		var args struct {
			Selector string `json:"selector"`
			ItemPatch
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return nil, invalidParams(err)
		}
		if strings.TrimSpace(args.Selector) == "" {
			return toolError("selector is required"), nil
		}
		updated, err := store.Update(args.Selector, args.ItemPatch)
		if err != nil {
			return toolError(err.Error()), nil
		}
		return toolJSON("Updated "+updated.Name+".", updated), nil

	case "remove_product":
		var args struct {
			Selector string `json:"selector"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return nil, invalidParams(err)
		}
		removed, err := store.Delete(args.Selector)
		if err != nil {
			return toolError(err.Error()), nil
		}
		return toolJSON("Removed "+removed.Name+".", removed), nil

	case "set_profile":
		var profile Profile
		if err := json.Unmarshal(params.Arguments, &profile); err != nil {
			return nil, invalidParams(err)
		}
		if profile.URL != "" {
			if err := validateURL(profile.URL); err != nil {
				return toolError(err.Error()), nil
			}
		}
		data, err := store.SetProfile(profile)
		if err != nil {
			return toolError(err.Error()), nil
		}
		return toolJSON("Profile updated.", data.Profile), nil
	}
	return nil, &rpcError{Code: -32602, Message: "unknown tool"}
}

func invalidParams(err error) *rpcError {
	return &rpcError{Code: -32602, Message: "invalid tool arguments: " + err.Error()}
}

func toolJSON(text string, structured interface{}) interface{} {
	b, _ := json.MarshalIndent(structured, "", "  ")
	return mcpToolResult{
		Content:           []mcpTextContent{{Type: "text", Text: text + "\n" + string(b)}},
		StructuredContent: structured,
	}
}

func toolError(text string) interface{} {
	return mcpToolResult{
		Content: []mcpTextContent{{Type: "text", Text: text}},
		IsError: true,
	}
}
