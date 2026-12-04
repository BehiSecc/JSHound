package input

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTLSServer starts a server with a certificate that no client trusts, and
// keeps the expected handshake failures out of the test log.
func newTLSServer(handler http.Handler) *httptest.Server {
	server := httptest.NewUnstartedServer(handler)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	return server
}

func TestFetcherRejectsSelfSignedCertificateByDefault(t *testing.T) {
	server := newTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	_, err := NewFetcher(Options{}).Fetch(context.Background(), server.URL+"/app.js")
	if err == nil || !IsCertificateError(err) {
		t.Fatalf("err = %v, want a certificate verification error", err)
	}
}

func TestInsecureFetcherAcceptsSelfSignedCertificate(t *testing.T) {
	server := newTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	source, err := NewFetcher(Options{Insecure: true}).Fetch(context.Background(), server.URL+"/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if string(source.Data) != "ok" {
		t.Fatalf("data = %q", source.Data)
	}
}

func TestInsecureFetcherKeepsCallerClientVerified(t *testing.T) {
	transport := &http.Transport{}
	NewFetcher(Options{Client: &http.Client{Transport: transport}, Insecure: true})
	if transport.TLSClientConfig != nil && transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("caller transport now skips certificate verification")
	}
}
