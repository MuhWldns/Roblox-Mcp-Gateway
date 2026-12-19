package dashboardauth

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/aarondl/authboss/v3"
	"robloxkit/internal/credential"
)

const Provider = "dashboard"

var ErrDenied = errors.New("dashboardauth: access denied")
var ErrExists = errors.New("dashboardauth: account exists")
var ErrInvalid = errors.New("dashboardauth: invalid credentials")

type Identity struct{ Subject, DisplayName string }
type User struct{ ID, IdentityID, Subject, DisplayName string }
type Store interface {
	CreateDashboardAccount(context.Context, Identity, []byte) (string, error)
	DashboardPassword(context.Context, string) (string, []byte, error)
}
type Service struct {
	pepper    []byte
	store     Store
	hasher    authboss.Hasher
	dummyHash string
}

func New(pepper []byte, store Store) (*Service, error) {
	if len(pepper) == 0 || store == nil {
		return nil, errors.New("dashboardauth: pepper and store required")
	}
	hasher := authboss.NewBCryptHasher(12)
	dummyHash := "$2a$12$m2ZwBsEG4APqY6svNVHXcuMv9gmQEwdsC1im2dsMariq7u0bkSBAa"

	return &Service{pepper: append([]byte(nil), pepper...), store: store, hasher: hasher, dummyHash: dummyHash}, nil
}
func normalized(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
func Subject(email string, pepper []byte) string {
	d := credential.Digest("dashboard/subject\x00"+normalized(email), pepper)
	return hex.EncodeToString(d[:])
}
func loginInput(email, password string, pepper []byte) []byte {
	d := credential.Digest("dashboard/login\x00"+normalized(email)+"\x00"+password, pepper)
	return []byte(base64.RawURLEncoding.EncodeToString(d[:]))
}
func validEmail(email string) bool {
	a, e := mail.ParseAddress(email)
	return e == nil && a.Address == email && len(email) <= 254 && !strings.ContainsAny(email, "\x00\r\n")
}
func (s *Service) Register(ctx context.Context, email, password string) (string, error) {
	email = normalized(email)
	if !validEmail(email) || !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 || len(password) > 256 {
		return "", ErrInvalid
	}
	return s.runModule(ctx, Subject(email, s.pepper), string(loginInput(email, password, s.pepper)), true)
}
func (s *Service) Authenticate(ctx context.Context, email, password string) (string, error) {
	email = normalized(email)
	if !validEmail(email) || len(password) > 256 {
		return "", ErrDenied
	}
	id, err := s.runModule(ctx, Subject(email, s.pepper), string(loginInput(email, password, s.pepper)), false)
	if errors.Is(err, ErrDenied) {
		return "", ErrDenied
	}
	if err != nil {
		return "", fmt.Errorf("authenticate dashboard account: %w", err)
	}
	return id, nil
}
