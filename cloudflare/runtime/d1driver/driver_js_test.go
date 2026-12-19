//go:build js && wasm

package d1driver

import (
	"context"
	"strings"
	"syscall/js"
	"testing"
)

func TestRejectedPromisePreservesConstraint(t *testing.T) {
	const message = "D1_ERROR: CHECK constraint failed: ok = 1"
	reason := js.Global().Get("Error").New(message)
	promise := js.Global().Get("Promise").Call("reject", reason)
	if _, err := await(context.Background(), promise); err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("lost D1 constraint details: %v", err)
	}
}
