package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// Shared helpers for the Network V2 command tests. Responses are built as
// plain maps so the tests describe the wire format the API returns.

const testNetV2Base = "/projects/proj-123/providers/Aruba.Network"

// netV2Path returns the test path of a Network V2 resource of project proj-123.
func netV2Path(segments ...string) string {
	return testNetV2Base + "/" + strings.Join(segments, "/")
}

// netV2Item returns a Network V2 resource as the API serves it.
func netV2Item(id, name, state string, props map[string]any) map[string]any {
	item := map[string]any{
		"metadata": map[string]any{
			"id":           id,
			"uri":          "/projects/proj-123/providers/Aruba.Network/x/" + id,
			"name":         name,
			"tags":         []string{"env=test"},
			"location":     map[string]any{"value": "ITBG-Bergamo"},
			"creationDate": "2026-12-01T10:00:00Z",
			"createdBy":    "tester",
		},
		"status": map[string]any{"state": state},
	}
	if props != nil {
		item["properties"] = props
	}
	return item
}

// netV2List wraps items in a list response.
func netV2List(items ...map[string]any) map[string]any {
	if items == nil {
		items = []map[string]any{}
	}
	return map[string]any{"total": len(items), "values": items}
}

// netV2Recorder captures the requests a handler receives.
type netV2Recorder struct {
	mu     sync.Mutex
	bodies []map[string]any
	raw    []string
	query  []string
}

// handler records the request body and query and answers with status/resp.
func (r *netV2Recorder) handler(status int, resp any) http.HandlerFunc {
	next := jsonResponse(status, resp)
	return func(w http.ResponseWriter, req *http.Request) {
		data, _ := io.ReadAll(req.Body)
		body := map[string]any{}
		if len(data) > 0 {
			_ = json.Unmarshal(data, &body)
		}
		r.mu.Lock()
		r.bodies = append(r.bodies, body)
		r.raw = append(r.raw, string(data))
		r.query = append(r.query, req.URL.Query().Get("api-version"))
		r.mu.Unlock()
		next(w, req)
	}
}

// last returns the body of the last recorded request.
func (r *netV2Recorder) last(t *testing.T) map[string]any {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.bodies) == 0 {
		t.Fatal("no request recorded")
	}
	return r.bodies[len(r.bodies)-1]
}

// lastRaw returns the raw body of the last recorded request.
func (r *netV2Recorder) lastRaw(t *testing.T) string {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.raw) == 0 {
		t.Fatal("no request recorded")
	}
	return r.raw[len(r.raw)-1]
}

// assertV2 fails unless every recorded request carried api-version=2.0.
func (r *netV2Recorder) assertV2(t *testing.T) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.query) == 0 {
		t.Fatal("no request recorded")
	}
	for _, q := range r.query {
		if q != "2.0" {
			t.Errorf("api-version = %q, want 2.0", q)
		}
	}
}

// count returns the number of recorded requests.
func (r *netV2Recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.bodies)
}

// jsonPath walks a decoded JSON document along keys; it returns nil when a
// key is missing.
func jsonPath(doc any, keys ...string) any {
	cur := doc
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur, ok = m[k]
		if !ok {
			return nil
		}
	}
	return cur
}

// hasJSONKey reports whether the object at keys[:len-1] contains keys[len-1].
func hasJSONKey(doc any, keys ...string) bool {
	parent := jsonPath(doc, keys[:len(keys)-1]...)
	m, ok := parent.(map[string]any)
	if !ok {
		return false
	}
	_, ok = m[keys[len(keys)-1]]
	return ok
}

// wantJSON fails unless the value at keys equals want (compared as JSON).
func wantJSON(t *testing.T, doc any, want any, keys ...string) {
	t.Helper()
	got, _ := json.Marshal(jsonPath(doc, keys...))
	exp, _ := json.Marshal(want)
	if string(got) != string(exp) {
		t.Errorf("%s = %s, want %s", strings.Join(keys, "."), got, exp)
	}
}

// wantOut fails unless out contains every one of parts.
func wantOut(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(out, p) {
			t.Errorf("output does not contain %q:\n%s", p, out)
		}
	}
}

func TestNetworkV2Helpers(t *testing.T) {
	if got := networkV2Path("p1", "vpcs", "v1"); got != "/projects/p1/providers/Aruba.Network/vpcs/v1" {
		t.Errorf("networkV2Path = %q", got)
	}
	if got := formatNetworkV2List(nil); got != "[]" {
		t.Errorf("formatNetworkV2List(nil) = %q", got)
	}
	if got := formatNetworkV2List([]string{"a", "b"}); got != "[a b]" {
		t.Errorf("formatNetworkV2List = %q", got)
	}
	for _, tc := range []struct {
		name    string
		wantErr bool
	}{{"ok-name", false}, {"ab", true}, {strings.Repeat("x", 65), true}, {"", true}} {
		if err := validateNetworkV2Name(tc.name); (err != nil) != tc.wantErr {
			t.Errorf("validateNetworkV2Name(%q) err=%v wantErr=%v", tc.name, err, tc.wantErr)
		}
	}
	if err := validateNetworkV2Region(""); err != nil {
		t.Errorf("empty region must be accepted: %v", err)
	}
	if err := validateNetworkV2Region("nowhere"); err == nil {
		t.Error("unknown region must be rejected")
	}
	if err := validateNetworkV2BillingPeriod("Hour"); err != nil {
		t.Errorf("Hour must be accepted: %v", err)
	}
	if err := validateNetworkV2BillingPeriod("Decade"); err == nil {
		t.Error("unknown billing period must be rejected")
	}
}
