//go:build !js || !wasm

package d1driver

import (
	"context"
	"errors"
)

// Batch is available only inside the Worker Wasm runtime.
func Batch(context.Context, []Statement) ([]Result, error) {
	return nil, errors.New("D1 binding requires js/wasm")
}
