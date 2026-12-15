package ingress

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mishmesh/mishmesh/internal/store"
)

type responseFixtures map[string][]byte

func (fixtures responseFixtures) RoundTrip(req *http.Request) (*http.Response, error) {
	body := fixtures[req.URL.Path]
	return &http.Response{
		Request:       req,
		StatusCode:    http.StatusOK,
		Header:        make(http.Header),
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
	}, nil
}

func newFixtureIngress(fixtures responseFixtures) *Ingress {
	ing := &Ingress{log: slog.Default()}
	ing.proxy = ing.newProxy(0)
	ing.proxy.Transport = fixtures
	return ing
}

func TestProxyResponseBuffers(t *testing.T) {
	fixtures := responseFixtures{
		"/large": bytes.Repeat([]byte("abcdef"), 16000),
		"/small": []byte("xyz"),
		"/empty": nil,
	}
	ing := newFixtureIngress(fixtures)
	if ing.proxy.BufferPool == nil {
		t.Fatal("missing proxy response buffer pool")
	}
	for path, want := range fixtures {
		t.Run(path[1:], func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest("GET", path, nil)
			for range 16 {
				w := httptest.NewRecorder()
				ing.proxyHTTP(w, req, nil, &store.Endpoint{}, path, 0)
				if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), want) {
					t.Fatalf("got status %d and %d bytes, want 200 and %d bytes", w.Code, w.Body.Len(), len(want))
				}
			}
		})
	}
}

func TestProxyResponseBuffersCleared(t *testing.T) {
	pool := newFixtureIngress(nil).proxy.BufferPool
	if pool == nil {
		t.Fatal("missing proxy response buffer pool")
	}
	buf := pool.Get()
	if len(buf) != 32*1024 {
		t.Fatalf("unexpected buffer size %d", len(buf))
	}
	for i := range buf {
		buf[i] = 0xff
	}
	pool.Put(buf)
	clean := pool.Get()
	defer pool.Put(clean)
	if !bytes.Equal(clean, make([]byte, 32*1024)) {
		t.Fatal("returned buffer contains stale bytes")
	}
}

func BenchmarkProxySmallResponse(b *testing.B) {
	benchmarkProxyResponse(b, 256)
}

func BenchmarkProxyLargeResponse(b *testing.B) {
	benchmarkProxyResponse(b, 256*1024)
}

func benchmarkProxyResponse(b *testing.B, size int) {
	ing := newFixtureIngress(responseFixtures{"/": bytes.Repeat([]byte("x"), size)})
	req := httptest.NewRequest("GET", "/", nil)
	ep := &store.Endpoint{}
	b.ReportAllocs()
	for b.Loop() {
		w := httptest.NewRecorder()
		ing.proxyHTTP(w, req, nil, ep, "/", 0)
		if w.Code != http.StatusOK || w.Body.Len() != size {
			b.Fatal("unexpected response")
		}
	}
}
