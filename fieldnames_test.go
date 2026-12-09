//nolint:testpackage // builds the unexported probe to reach the status handler
package probez

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type failingWriter struct {
	header http.Header
}

func (w *failingWriter) Header() http.Header { return w.header }

func (*failingWriter) WriteHeader(int) {}

func (*failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestFieldNames pins the key under which a failure is logged: "error", the
// name zerolog and most log pipelines use, not "err".
func TestFieldNames(t *testing.T) {
	t.Parallel()

	t.Run("status_encode_failure_uses_error_key", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		p := newProbe(0, WithLogger(slog.New(slog.NewJSONHandler(&buf, nil))))
		p.handleStatus(
			&failingWriter{header: http.Header{}},
			httptest.NewRequest(http.MethodGet, "/status", nil),
		)

		var line map[string]any

		require.NoError(t, json.Unmarshal(buf.Bytes(), &line))
		require.Equal(t, "write failed", line["error"])
		require.NotContains(t, line, "err")
	})
}
