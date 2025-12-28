package benchmark

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/x86txt/goWebBench/internal/types"
)

func TestRunTimingTest_Success_WithBreakdown(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r
		time.Sleep(20 * time.Millisecond) // server processing

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))

		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		time.Sleep(30 * time.Millisecond) // simulate transfer delay
		_, _ = w.Write([]byte("world"))
	}))
	defer srv.Close()

	runner := NewRunner()
	cfg := types.RequestConfig{
		URL:             srv.URL,
		Method:          "GET",
		FollowRedirects: true,
	}

	res, err := runner.RunTimingTest(context.Background(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v (result=%+v)", err, res)
	}
	if res == nil {
		t.Fatalf("expected result, got nil")
	}
	if res.Error != "" {
		t.Fatalf("expected empty Error, got %q", res.Error)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}
	if res.BytesRead != 10 {
		t.Fatalf("expected BytesRead=10, got %d", res.BytesRead)
	}
	if res.EndUnixMs < res.StartUnixMs {
		t.Fatalf("expected EndUnixMs >= StartUnixMs, got start=%d end=%d", res.StartUnixMs, res.EndUnixMs)
	}
	// These should be non-zero due to the explicit sleeps (millisecond resolution).
	if res.Timings.ServerProcessingMs <= 0 {
		t.Fatalf("expected ServerProcessingMs > 0, got %d", res.Timings.ServerProcessingMs)
	}
	if res.Timings.ContentTransferMs <= 0 {
		t.Fatalf("expected ContentTransferMs > 0, got %d", res.Timings.ContentTransferMs)
	}
}

func TestRunTimingTest_FollowRedirectsFalse(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.Redirect(w, r, "/final", http.StatusFound)
		case "/final":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	runner := NewRunner()
	cfg := types.RequestConfig{
		URL:             srv.URL + "/",
		FollowRedirects: false,
	}

	res, err := runner.RunTimingTest(context.Background(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v (result=%+v)", err, res)
	}
	if res.StatusCode != http.StatusFound {
		t.Fatalf("expected status %d, got %d", http.StatusFound, res.StatusCode)
	}
}

func TestRunTimingTest_MaxRedirectsExceeded(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/loop", http.StatusFound)
	}))
	defer srv.Close()

	runner := NewRunner()
	cfg := types.RequestConfig{
		URL:             srv.URL + "/loop",
		FollowRedirects: true,
		MaxRedirects:    2,
	}

	res, err := runner.RunTimingTest(context.Background(), cfg)
	if err == nil {
		t.Fatalf("expected error, got nil (result=%+v)", res)
	}
	if res == nil {
		t.Fatalf("expected partial result, got nil")
	}
	if res.Error == "" {
		t.Fatalf("expected result.Error to be set")
	}
}

func TestRunTimingTest_ConnectionReuse(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	runner := NewRunner()
	cfg := types.RequestConfig{
		URL:             srv.URL,
		FollowRedirects: true,
	}

	res1, err1 := runner.RunTimingTest(context.Background(), cfg)
	if err1 != nil {
		t.Fatalf("unexpected error on first request: %v", err1)
	}
	res2, err2 := runner.RunTimingTest(context.Background(), cfg)
	if err2 != nil {
		t.Fatalf("unexpected error on second request: %v", err2)
	}

	if res1.ConnectionReused {
		t.Fatalf("expected first request ConnectionReused=false, got true")
	}
	if !res2.ConnectionReused {
		t.Fatalf("expected second request ConnectionReused=true, got false")
	}
}

func TestRunTimingTest_InvalidURL(t *testing.T) {
	t.Parallel()

	runner := NewRunner()
	cfg := types.RequestConfig{
		URL: "notaurl",
	}

	res, err := runner.RunTimingTest(context.Background(), cfg)
	if err == nil {
		t.Fatalf("expected error, got nil (result=%+v)", res)
	}
	if res != nil {
		t.Fatalf("expected nil result for validation error, got %+v", res)
	}
}
