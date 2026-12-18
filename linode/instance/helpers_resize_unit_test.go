//go:build unit

package instance

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/linode/linodego/v2"
)

// The resize succeeds, then the API fails while we wait for the Instance to be
// offline.
func TestChangeInstanceTypeStatusError(t *testing.T) {
	var resized atomic.Bool
	event := `{"id":5,"action":"linode_resize","status":"finished",` +
		`"created":"2026-01-01T00:00:00","entity":{"id":1,"type":"linode"}}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/linode/instances/1/resize"):
			resized.Store(true)
			fmt.Fprint(w, `{}`)
		case strings.HasSuffix(r.URL.Path, "/account/events/5"):
			fmt.Fprint(w, event)
		case strings.HasSuffix(r.URL.Path, "/account/events"):
			data := ""
			if resized.Load() {
				data = event
			}
			fmt.Fprintf(w, `{"data":[%s],"page":1,"pages":1,"results":1}`, data)
		case strings.HasSuffix(r.URL.Path, "/linode/instances/1") && !resized.Load():
			fmt.Fprint(w, `{"id":1,"status":"offline"}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"errors":[{"reason":"unavailable"}]}`)
		}
	}))
	defer server.Close()

	client, err := linodego.NewClient(nil)
	if err != nil {
		t.Fatal(err)
	}
	client.SetBaseURL(server.URL).SetPollDelay(time.Millisecond).SetRetryCount(0)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err = changeInstanceType(
		ctx, &client, 1, "g6-standard-2", linodego.WarmMigration, false, nil)

	want := "Error waiting for Instance 1 to enter offline state"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got error %v, want it to contain %q", err, want)
	}
}
