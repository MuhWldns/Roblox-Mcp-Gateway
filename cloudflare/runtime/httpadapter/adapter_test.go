package httpadapter

import (
	"fmt"
	"net/http"
	"testing"
)

func TestServe(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", r.Header.Get("X-Test"))
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, r.Method, " ", r.RequestURI)
	})
	reply, err := Serve(handler, Exchange{Method: "POST", URL: "https://example.com/api?x=1", Header: http.Header{"X-Test": {"value"}}})
	if err != nil || reply.Status != 201 || reply.Header.Get("X-Test") != "value" || string(reply.Body) != "POST /api?x=1" {
		t.Fatalf("reply=%+v err=%v", reply, err)
	}
}

func TestInvalidRequest(t *testing.T) {
	if _, err := Serve(http.NotFoundHandler(), Exchange{Method: "bad method", URL: "https://example.com"}); err == nil {
		t.Fatal("expected invalid method error")
	}
}

func TestWorkerPeerAddress(t *testing.T) {
	for _, test := range []struct{ peer, want string }{
		{"203.0.113.7", "203.0.113.7:0"},
		{"2001:db8::2", "[2001:db8::2]:0"},
		{"", ""},
		{"invalid", ""},
	} {
		header := http.Header{}
		header.Set("CF-Connecting-IP", test.peer)
		header.Set("X-Forwarded-For", "198.51.100.22")
		_, err := Serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.RemoteAddr != test.want {
				t.Errorf("peer %q gave %q, want %q", test.peer, r.RemoteAddr, test.want)
			}
		}), Exchange{Method: "GET", URL: "https://example.test/", Header: header})
		if err != nil {
			t.Fatal(err)
		}
	}
}
