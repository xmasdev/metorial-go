package endpoint

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The API (and the Node SDK, which uses qs.stringify) expects list filters as
// key[0]=a&key[1]=b and range filters as key[gt]=x, not Go's %v formatting.
func TestEncodeQueryNested(t *testing.T) {
	tests := []struct {
		name  string
		query map[string]any
		want  string
	}{
		{
			name:  "scalars",
			query: map[string]any{"limit": float64(10), "order": "asc"},
			want:  "limit=10&order=asc",
		},
		{
			name:  "slice",
			query: map[string]any{"id": []any{"a", "b"}},
			want:  "id%5B0%5D=a&id%5B1%5D=b",
		},
		{
			name:  "typed slice",
			query: map[string]any{"id": []string{"a", "b"}},
			want:  "id%5B0%5D=a&id%5B1%5D=b",
		},
		{
			name:  "map",
			query: map[string]any{"created_at": map[string]any{"gt": "2026-01-01T00:00:00Z"}},
			want:  "created_at%5Bgt%5D=2026-01-01T00%3A00%3A00Z",
		},
		{
			name:  "nested",
			query: map[string]any{"filter": map[string]any{"status": []any{"active", "failed"}}},
			want:  "filter%5Bstatus%5D%5B0%5D=active&filter%5Bstatus%5D%5B1%5D=failed",
		},
		{
			name:  "empty slice is omitted",
			query: map[string]any{"id": []any{}, "limit": float64(5)},
			want:  "limit=5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := encodeQuery(tt.query); got != tt.want {
				t.Errorf("encodeQuery() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestClientSendsNestedQuery(t *testing.T) {
	var rawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", "2024-01-01", nil)
	err := client.Get(&Request{
		Path: []string{"sessions"},
		Query: StructToQuery(struct {
			Id        []string          `json:"id"`
			CreatedAt map[string]string `json:"created_at"`
		}{
			Id:        []string{"ses_1", "ses_2"},
			CreatedAt: map[string]string{"gt": "2026-01-01T00:00:00Z"},
		}),
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "created_at%5Bgt%5D=2026-01-01T00%3A00%3A00Z&id%5B0%5D=ses_1&id%5B1%5D=ses_2"
	if rawQuery != want {
		t.Errorf("query = %q, want %q", rawQuery, want)
	}
}
