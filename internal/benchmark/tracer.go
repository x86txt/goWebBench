package benchmark

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"

	"github.com/x86txt/goWebBench/internal/interfaces"
	"github.com/x86txt/goWebBench/internal/types"
)

// Runner implements interfaces.BenchmarkRunner using net/http and net/http/httptrace.
//
// Runner maintains a small pool of reusable transports keyed by a subset of RequestConfig
// flags so repeated calls can reuse connections (keep-alive), which is important for
// realistic measurements and for detecting connection reuse.
type Runner struct {
	mu         sync.Mutex
	transports map[transportKey]*http.Transport
}

type transportKey struct {
	insecureSkipVerify bool
	disableCompression bool
	disableKeepAlives  bool
}

var _ interfaces.BenchmarkRunner = (*Runner)(nil)

func NewRunner() *Runner {
	return &Runner{
		transports: make(map[transportKey]*http.Transport),
	}
}

func (r *Runner) getTransport(cfg types.RequestConfig) *http.Transport {
	key := transportKey{
		insecureSkipVerify: cfg.InsecureSkipVerify,
		disableCompression: cfg.DisableCompression,
		disableKeepAlives:  cfg.DisableKeepAlives,
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if tr, ok := r.transports[key]; ok {
		return tr
	}

	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,

		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,

		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,

		DisableCompression: cfg.DisableCompression,
		DisableKeepAlives:  cfg.DisableKeepAlives,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.InsecureSkipVerify, //nolint:gosec // user-controlled; benchmarking can target self-signed endpoints.
		},
	}

	r.transports[key] = tr
	return tr
}

// RunTimingTest executes a single HTTP request and returns an httpstat-style timing breakdown.
//
// On runtime failures (request execution / body read), this returns a partially populated
// TimingResult alongside a non-nil error, with result.Error set.
func (r *Runner) RunTimingTest(ctx context.Context, cfg types.RequestConfig) (*types.TimingResult, error) {
	start := time.Now()

	res := &types.TimingResult{
		Request:     cfg,
		StartUnixMs: start.UnixMilli(),
	}

	// Apply per-request timeout if requested.
	if cfg.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.TimeoutMs.Duration())
		defer cancel()
	}

	req, err := buildRequest(ctx, cfg)
	if err != nil {
		return nil, err
	}

	var (
		dnsStart, dnsDone               time.Time
		connectStart, connectDone       time.Time
		tlsStart, tlsDone               time.Time
		wroteRequest, firstResponseByte time.Time

		connectionReused bool
		remoteAddr       string
		proto            string
		statusCode       int
		bytesRead        int64
	)

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			_ = info
			dnsStart = time.Now()
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			_ = info
			dnsDone = time.Now()
		},
		ConnectStart: func(network, addr string) {
			_, _ = network, addr
			connectStart = time.Now()
		},
		ConnectDone: func(network, addr string, err error) {
			_, _, _ = network, addr, err
			connectDone = time.Now()
		},
		TLSHandshakeStart: func() {
			tlsStart = time.Now()
		},
		TLSHandshakeDone: func(cs tls.ConnectionState, err error) {
			_, _ = cs, err
			tlsDone = time.Now()
		},
		GotConn: func(info httptrace.GotConnInfo) {
			connectionReused = info.Reused
			if info.Conn != nil && info.Conn.RemoteAddr() != nil {
				remoteAddr = info.Conn.RemoteAddr().String()
			}
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			_ = info
			wroteRequest = time.Now()
		},
		GotFirstResponseByte: func() {
			firstResponseByte = time.Now()
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	client := buildHTTPClient(cfg, r.getTransport(cfg))
	httpRes, err := client.Do(req)
	if httpRes != nil {
		proto = httpRes.Proto
		statusCode = httpRes.StatusCode
		// Ensure we always close the body.
		defer httpRes.Body.Close()
		if httpRes.Body != nil {
			n, copyErr := io.Copy(io.Discard, httpRes.Body)
			bytesRead = n
			if err == nil && copyErr != nil {
				err = copyErr
			}
		}
	}

	end := time.Now()
	res.EndUnixMs = end.UnixMilli()

	// Populate result fields.
	res.StatusCode = statusCode
	res.Proto = proto
	res.RemoteAddr = remoteAddr
	res.ConnectionReused = connectionReused
	res.BytesRead = bytesRead

	// Compute timings (best-effort).
	total := end.Sub(start)
	res.Timings.TotalMs = types.DurationMsFrom(total)

	if !dnsStart.IsZero() && !dnsDone.IsZero() && dnsDone.After(dnsStart) {
		res.Timings.DNSLookupMs = types.DurationMsFrom(dnsDone.Sub(dnsStart))
	}
	if !connectStart.IsZero() && !connectDone.IsZero() && connectDone.After(connectStart) {
		res.Timings.TCPConnectMs = types.DurationMsFrom(connectDone.Sub(connectStart))
	}
	if !tlsStart.IsZero() && !tlsDone.IsZero() && tlsDone.After(tlsStart) {
		res.Timings.TLSHandshakeMs = types.DurationMsFrom(tlsDone.Sub(tlsStart))
	}
	if !wroteRequest.IsZero() && !firstResponseByte.IsZero() && firstResponseByte.After(wroteRequest) {
		res.Timings.ServerProcessingMs = types.DurationMsFrom(firstResponseByte.Sub(wroteRequest))
	}
	if !firstResponseByte.IsZero() && end.After(firstResponseByte) {
		res.Timings.ContentTransferMs = types.DurationMsFrom(end.Sub(firstResponseByte))
	}

	if err != nil {
		res.Error = err.Error()
		return res, err
	}

	return res, nil
}
