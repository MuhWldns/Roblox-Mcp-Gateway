//go:build js && wasm

// Package cfsocket bridges Cloudflare socket streams to net.Conn for Go drivers.
package cfsocket

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"syscall/js"
	"time"
)

type result struct {
	value js.Value
	err   error
}

func await(ctx context.Context, promise js.Value) (js.Value, error) {
	ch := make(chan result, 1)
	var ok, fail js.Func
	ok = js.FuncOf(func(_ js.Value, args []js.Value) any { ch <- result{value: args[0]}; return nil })
	fail = js.FuncOf(func(_ js.Value, args []js.Value) any {
		ch <- result{err: fmt.Errorf("socket operation: %s", args[0].String())}
		return nil
	})
	promise.Call("then", ok, fail)
	select {
	case r := <-ch:
		ok.Release()
		fail.Release()
		return r.value, r.err
	case <-ctx.Done():
		// Keep callbacks alive until the promise settles.
		go func() { <-ch; ok.Release(); fail.Release() }()
		return js.Undefined(), ctx.Err()
	}
}

// Dial opens a socket through the Worker-provided factory. The factory must close
// pending reads and writes when close is called.
func Dial(ctx context.Context, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("split address: %w", err)
	}
	factory := js.Global().Get("robloxkitSocketFactory")
	if factory.Type() != js.TypeFunction {
		return nil, fmt.Errorf("socket factory unavailable")
	}
	socket := factory.Invoke(host, port)
	if _, err := await(ctx, socket.Get("opened")); err != nil {
		socket.Call("close")
		return nil, err
	}
	return &conn{socket: socket}, nil
}

type conn struct {
	socket                      js.Value
	readMu, writeMu, mu         sync.Mutex
	remaining                   []byte
	closed                      bool
	readDeadline, writeDeadline time.Time
}

func (c *conn) operation(deadline time.Time, method string, args ...any) (js.Value, error) {
	ctx := context.Background()
	var cancel context.CancelFunc
	if !deadline.IsZero() {
		ctx, cancel = context.WithDeadline(ctx, deadline)
		defer cancel()
	}
	if err := ctx.Err(); err != nil {
		return js.Undefined(), err
	}
	value, err := await(ctx, c.socket.Call(method, args...))
	if err != nil && ctx.Err() != nil {
		_ = c.Close()
		return js.Undefined(), ctx.Err()
	}
	return value, err
}

func (c *conn) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	c.readMu.Lock()
	defer c.readMu.Unlock()
	for len(c.remaining) == 0 {
		c.mu.Lock()
		deadline, closed := c.readDeadline, c.closed
		c.mu.Unlock()
		if closed {
			return 0, net.ErrClosed
		}
		value, err := c.operation(deadline, "read")
		if err != nil {
			return 0, err
		}
		if value.IsNull() {
			return 0, io.EOF
		}
		c.remaining = make([]byte, value.Get("byteLength").Int())
		js.CopyBytesToGo(c.remaining, value)
	}
	n := copy(p, c.remaining)
	c.remaining = c.remaining[n:]
	return n, nil
}

func (c *conn) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.Lock()
	deadline, closed := c.writeDeadline, c.closed
	c.mu.Unlock()
	if closed {
		return 0, net.ErrClosed
	}
	data := js.Global().Get("Uint8Array").New(len(p))
	js.CopyBytesToJS(data, p)
	if _, err := c.operation(deadline, "write", data); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		c.socket.Call("close")
	}
	return nil
}

type address string

func (a address) Network() string    { return "cloudflare" }
func (a address) String() string     { return string(a) }
func (c *conn) LocalAddr() net.Addr  { return address("worker") }
func (c *conn) RemoteAddr() net.Addr { return address("remote") }
func (c *conn) SetDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.readDeadline, c.writeDeadline = t, t
	return nil
}
func (c *conn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.readDeadline = t
	return nil
}
func (c *conn) SetWriteDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.writeDeadline = t
	return nil
}
