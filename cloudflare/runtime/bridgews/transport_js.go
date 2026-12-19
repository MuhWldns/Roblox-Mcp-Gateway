//go:build js && wasm

// Package bridgews connects a non-hibernating Durable Object WebSocket to the hub.
package bridgews

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"syscall/js"
	"time"

	"github.com/coder/websocket"

	"robloxkit/internal/bridgehub"
	"robloxkit/internal/httpserver"
	"robloxkit/pkg/bridgeproto"
)

const maxFrame = 1 << 20

type socket struct {
	id       string
	incoming chan []byte
	done     chan struct{}
	once     sync.Once
	mu       sync.Mutex
	device   string
	ping     string
	pong     chan struct{}
	seq      uint64
}

var sockets = struct {
	sync.Mutex
	m map[string]*socket
}{m: make(map[string]*socket)}

func lookup(id string) *socket { sockets.Lock(); defer sockets.Unlock(); return sockets.m[id] }
func (s *socket) finish() {
	s.once.Do(func() { close(s.done); sockets.Lock(); delete(sockets.m, s.id); sockets.Unlock() })
}
func (s *socket) Read(ctx context.Context) (websocket.MessageType, []byte, error) {
	select {
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	case <-s.done:
		return 0, nil, bridgehub.ErrConnectionClosed
	case b := <-s.incoming:
		return websocket.MessageBinary, b, nil
	}
}
func (s *socket) Write(ctx context.Context, _ websocket.MessageType, b []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(b) > maxFrame {
		return errors.New("bridge frame too large")
	}
	select {
	case <-s.done:
		return bridgehub.ErrConnectionClosed
	default:
	}
	data := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(data, b)
	fn := js.Global().Get("robloxkitSocketSend")
	if fn.Type() != js.TypeFunction || !fn.Invoke(s.id, data).Bool() {
		return bridgehub.ErrConnectionClosed
	}
	return nil
}

// Ping uses an authenticated application heartbeat because Workers expose no
// protocol-level ping. The Bridge echoes its nonce in a heartbeat envelope.
func (s *socket) Ping(ctx context.Context) error {
	s.mu.Lock()
	s.seq++
	nonce := fmt.Sprint(s.seq)
	s.ping = nonce
	s.pong = make(chan struct{})
	pong := s.pong
	device := s.device
	s.mu.Unlock()
	payload, _ := json.Marshal(map[string]string{"ping": nonce})
	b, err := bridgeproto.Encode(bridgeproto.Envelope{Version: bridgeproto.Version, Type: bridgeproto.TypeHeartbeat, DeviceID: device, Payload: payload}, bridgeproto.Limits{MaxPayloadBytes: maxFrame})
	if err != nil {
		return err
	}
	if err = s.Write(ctx, websocket.MessageBinary, b); err != nil {
		return err
	}
	select {
	case <-pong:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return bridgehub.ErrConnectionClosed
	}
}
func (s *socket) Close(code websocket.StatusCode, reason string) error {
	fn := js.Global().Get("robloxkitSocketClose")
	if fn.Type() == js.TypeFunction {
		fn.Invoke(s.id, int(code), reason)
	}
	s.finish()
	return nil
}
func (s *socket) CloseNow() error { return s.Close(websocket.StatusGoingAway, "closed") }
func (s *socket) receive(b []byte) bool {
	// Let the hub validate ordinary frames once. Only the outstanding
	// liveness challenge needs to be intercepted by this transport.
	s.mu.Lock()
	pending := s.pong != nil
	s.mu.Unlock()
	if pending {
		env, err := bridgeproto.Decode(b, bridgeproto.Limits{MaxPayloadBytes: maxFrame})
		var p struct {
			Ping string `json:"ping"`
		}
		if err == nil && env.Type == bridgeproto.TypeHeartbeat && json.Unmarshal(env.Payload, &p) == nil && p.Ping != "" {
			s.mu.Lock()
			if s.ping == p.Ping && s.pong != nil && s.device == env.DeviceID {
				close(s.pong)
				s.pong = nil
				s.ping = ""
				s.mu.Unlock()
				return true
			}
			s.mu.Unlock()
		}
	}
	select {
	case <-s.done:
		return false
	default:
	}
	select {
	case s.incoming <- b:
		return true
	default:
		return false
	}
}

// Install registers the Worker callbacks once per Go runtime.
func Install(hub *bridgehub.Hub, limits *httpserver.Limiter) {
	js.Global().Set("robloxkitBridgeOpen", js.FuncOf(func(_ js.Value, args []js.Value) any {
		key := httpserver.Key{Class: httpserver.ClassWSS, ID: args[2].String()}
		if !limits.Allow(time.Now(), key, 1).Allowed {
			return 429
		}
		id, authorization := args[0].String(), args[1].String()
		executor := js.FuncOf(func(_ js.Value, cb []js.Value) any {
			resolve := cb[0]
			go func() {
				err := hub.ServeTransport(context.Background(), authorization, func(deviceID string) bridgehub.Transport {
					s := &socket{id: id, device: deviceID, incoming: make(chan []byte, 64), done: make(chan struct{})}
					sockets.Lock()
					if _, exists := sockets.m[id]; exists {
						sockets.Unlock()
						resolve.Invoke(401)
						return nil
					}
					sockets.m[id] = s
					sockets.Unlock()
					resolve.Invoke(101)
					return s
				})
				if err != nil {
					resolve.Invoke(401)
				}
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
	js.Global().Set("robloxkitBridgeMessage", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 2 {
			return false
		}
		s := lookup(args[0].String())
		if s == nil {
			return false
		}
		n := args[1].Get("byteLength").Int()
		if n > maxFrame {
			return false
		}
		b := make([]byte, n)
		js.CopyBytesToGo(b, args[1])
		return s.receive(b)
	}))
	js.Global().Set("robloxkitBridgeClosed", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 {
			if s := lookup(args[0].String()); s != nil {
				s.finish()
			}
		}
		return nil
	}))
}
