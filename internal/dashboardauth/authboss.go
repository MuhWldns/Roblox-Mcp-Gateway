package dashboardauth

import (
	"context"
	"errors"
	"net/http"

	"github.com/aarondl/authboss/v3"
	"github.com/aarondl/authboss/v3/auth"
	"github.com/aarondl/authboss/v3/register"
)

type attemptKey struct{}
type attempt struct {
	service               *Service
	subject, password, id string
	result                error
	authenticated         bool
}

func attemptFrom(ctx context.Context) *attempt { return ctx.Value(attemptKey{}).(*attempt) }

type accountUser struct{ pid, password string }

func (u *accountUser) GetPID() string       { return u.pid }
func (u *accountUser) PutPID(p string)      { u.pid = p }
func (u *accountUser) GetPassword() string  { return u.password }
func (u *accountUser) PutPassword(p string) { u.password = p }

type accountStorer struct{}

func (accountStorer) New(context.Context) authboss.User { return &accountUser{} }
func (accountStorer) Load(ctx context.Context, subject string) (authboss.User, error) {
	a := attemptFrom(ctx)
	id, hash, err := a.service.store.DashboardPassword(ctx, subject)
	if errors.Is(err, ErrDenied) {
		_ = a.service.hasher.CompareHashAndPassword(a.service.dummyHash, a.password)
		return nil, authboss.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	a.id = id
	return &accountUser{pid: subject, password: string(hash)}, nil
}
func (accountStorer) Save(context.Context, authboss.User) error {
	return errors.New("dashboardauth: unsupported save")
}
func (accountStorer) Create(ctx context.Context, user authboss.User) error {
	a := attemptFrom(ctx)
	u := user.(*accountUser)
	id, err := a.service.store.CreateDashboardAccount(ctx, Identity{u.pid, "Personal account"}, []byte(u.password))
	if errors.Is(err, ErrExists) {
		a.result = ErrExists
		return authboss.ErrUserFound
	}
	if err != nil {
		return err
	}
	a.id = id
	return nil
}

type inputValues struct{ subject, password string }

func (v inputValues) GetPID() string      { return v.subject }
func (v inputValues) GetPassword() string { return v.password }
func (v inputValues) Validate() []error   { return nil }

type bodyReader struct{}

func (bodyReader) Read(_ string, r *http.Request) (authboss.Validator, error) {
	a := attemptFrom(r.Context())
	return inputValues{a.subject, a.password}, nil
}

type quietLogger struct{}

func (quietLogger) Info(string)  {}
func (quietLogger) Error(string) {}

type jsonResponder struct{}

func (jsonResponder) Respond(w http.ResponseWriter, r *http.Request, _ int, _ string, _ authboss.HTMLData) error {
	a := attemptFrom(r.Context())
	if a.result == nil {
		a.result = ErrDenied
	}
	w.WriteHeader(http.StatusUnauthorized)
	return nil
}

type successRedirector struct{}

func (successRedirector) Redirect(w http.ResponseWriter, _ *http.Request, _ authboss.RedirectOptions) error {
	w.WriteHeader(http.StatusOK)
	return nil
}

// Authboss session events are consumed internally. The gateway issues its existing
// opaque, revocable database session only after the module reports success.
type attemptState struct{ a *attempt }

func (s attemptState) ReadState(*http.Request) (authboss.ClientState, error) { return nil, nil }
func (s attemptState) WriteState(_ http.ResponseWriter, _ authboss.ClientState, events []authboss.ClientStateEvent) error {
	for _, e := range events {
		if e.Kind == authboss.ClientStateEventPut && e.Key == authboss.SessionKey && e.Value == s.a.subject {
			s.a.authenticated = true
		}
	}
	return nil
}

type discardResponse struct{ header http.Header }

func (w *discardResponse) Header() http.Header       { return w.header }
func (*discardResponse) Write(p []byte) (int, error) { return len(p), nil }
func (*discardResponse) WriteHeader(int)             {}

func (s *Service) runModule(ctx context.Context, subject, password string, signup bool) (string, error) {
	a := &attempt{service: s, subject: subject, password: password}
	ctx = context.WithValue(ctx, attemptKey{}, a)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://localhost/", nil)
	if err != nil {
		return "", err
	}
	ab := authboss.New()
	ab.Config.Storage.Server = accountStorer{}
	ab.Config.Storage.SessionState = attemptState{a}
	ab.Config.Core.Hasher = s.hasher
	ab.Config.Core.BodyReader = bodyReader{}
	ab.Config.Core.Logger = quietLogger{}
	ab.Config.Core.Responder = jsonResponder{}
	ab.Config.Core.Redirector = successRedirector{}
	w := ab.NewResponse(&discardResponse{header: make(http.Header)})
	req, err = ab.LoadClientState(w, req)
	if err != nil {
		return "", err
	}
	if signup {
		err = (&register.Register{Authboss: ab}).Post(w, req)
	} else {
		err = (&auth.Auth{Authboss: ab}).LoginPost(w, req)
	}
	if err != nil {
		return "", err
	}
	if a.result != nil {
		return "", a.result
	}
	if !a.authenticated || a.id == "" {
		return "", ErrDenied
	}
	return a.id, nil
}
