// Package httpadapter adapts bounded, buffered HTTP exchanges to an http.Handler.
package httpadapter

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
)

// Exchange represents one buffered request. Streaming and upgrades require a separate transport.
type Exchange struct {
	Method string
	URL    string
	Header http.Header
	Body   []byte
}

// Reply is a buffered HTTP response.
type Reply struct {
	Status int
	Header http.Header
	Body   []byte
}

// Serve invokes a handler with the supplied request. The caller must enforce its own request size limit.
func Serve(handler http.Handler, exchange Exchange) (Reply, error) {
	req, err := http.NewRequest(exchange.Method, exchange.URL, bytes.NewReader(exchange.Body))
	if err != nil {
		return Reply{}, fmt.Errorf("construct request: %w", err)
	}
	req.Header = exchange.Header.Clone()
	// Cloudflare supplies the peer address on the inbound Worker request.
	// Never use a forwarded chain provided by the client as a rate-limit key.
	if addr, err := netip.ParseAddr(req.Header.Get("CF-Connecting-IP")); err == nil && addr.Zone() == "" {
		req.RemoteAddr = netip.AddrPortFrom(addr.Unmap(), 0).String()
	}
	req.RequestURI = req.URL.RequestURI()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	response := recorder.Result()
	defer response.Body.Close()
	return Reply{Status: response.StatusCode, Header: response.Header.Clone(), Body: recorder.Body.Bytes()}, nil
}
