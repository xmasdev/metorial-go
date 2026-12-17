package metorial

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/metorial/metorial-go/v1/endpoints"
)

func TestManagementEndpointsInitialized(t *testing.T) {
	sdk, err := New(WithAPIKey("metorial_sk_test"), WithAPIHost("http://localhost"))
	if err != nil {
		t.Fatal(err)
	}
	if sdk.Management.Instance == nil {
		t.Fatal("sdk.Management.Instance is nil")
	}
}

func TestManagementInstanceGet(t *testing.T) {
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.Write([]byte(`{"id":"ins_1"}`))
	}))
	defer server.Close()

	sdk, err := New(WithAPIKey("metorial_sk_test"), WithAPIHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.Management.Instance.Get("ins_1"); err != nil {
		t.Fatal(err)
	}
	if path != "/instances/ins_1/instance" {
		t.Errorf("path = %q, want /instances/ins_1/instance", path)
	}
}

func TestListFiltersQueryString(t *testing.T) {
	var rawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		w.Write([]byte(`{"items":[]}`))
	}))
	defer server.Close()

	sdk, err := New(WithAPIKey("metorial_sk_test"), WithAPIHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}

	var ids any = []string{"cb_1", "cb_2"}
	createdAt := map[string]any{"gt": time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	limit := float64(10)
	if _, err := sdk.CallbackEvents.List(&endpoints.CallbackEventsEndpointListParams{
		Limit:      &limit,
		CallbackId: &ids,
		CreatedAt:  &createdAt,
	}); err != nil {
		t.Fatal(err)
	}

	want := "callback_id%5B0%5D=cb_1&callback_id%5B1%5D=cb_2&created_at%5Bgt%5D=2026-01-01T00%3A00%3A00Z&limit=10"
	if rawQuery != want {
		t.Errorf("query = %q,\n want %q", rawQuery, want)
	}
}
