package dashboardauth

import (
	"context"
	"errors"
	"testing"
)

type memoryStore map[string]struct {
	id   string
	hash []byte
}

func (m memoryStore) CreateDashboardAccount(_ context.Context, i Identity, hash []byte) (string, error) {
	if _, ok := m[i.Subject]; ok {
		return "", ErrExists
	}
	id := i.Subject
	m[i.Subject] = struct {
		id   string
		hash []byte
	}{id, hash}
	return id, nil
}
func (m memoryStore) DashboardPassword(_ context.Context, subject string) (string, []byte, error) {
	v, ok := m[subject]
	if !ok {
		return "", nil, ErrDenied
	}
	return v.id, v.hash, nil
}
func TestRegistrationAndLogin(t *testing.T) {
	s, err := New([]byte("test-pepper"), memoryStore{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = s.Register(ctx, "bad", "short"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid registration: %v", err)
	}
	id, err := s.Register(ctx, " Person@Example.test ", "long test password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Register(ctx, "person@example.test", "another long password"); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate: %v", err)
	}
	got, err := s.Authenticate(ctx, "PERSON@example.test", "long test password")
	if err != nil || got != id {
		t.Fatalf("login: %s %v", got, err)
	}
	if _, err = s.Authenticate(ctx, "person@example.test", "wrong password"); !errors.Is(err, ErrDenied) {
		t.Fatalf("wrong password: %v", err)
	}
	if _, err = s.Authenticate(ctx, "other@example.test", "long test password"); !errors.Is(err, ErrDenied) {
		t.Fatalf("other account: %v", err)
	}
}
