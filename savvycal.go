// Package savvycal is a SavvyCal API client for Laravel for Go: account, scheduling links (CRUD,
// duplicate, toggle, slots), events (list, create, cancel) and webhooks.
package savvycal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// BaseURL is the SavvyCal API base URL.
const BaseURL = "https://api.savvycal.com/v1"

// APIError is a refused call. Message comes from message or error; Body is the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "savvycal: " + e.Message }

// Result is a SavvyCal answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	Token   string        // SAVVYCAL_API_KEY, personal access token
	Timeout time.Duration // SAVVYCAL_TIMEOUT in seconds, default 8
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Timeout: 8 * time.Second} }

// SavvyCal is the SavvyCal API client.
type SavvyCal struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *SavvyCal {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &SavvyCal{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *SavvyCal { return &SavvyCal{config: cfg} }

// Register reads SAVVYCAL_*.
func (s *SavvyCal) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("SAVVYCAL_API_KEY", "")
	cfg.Timeout = time.Duration(env.Int("SAVVYCAL_TIMEOUT", 8)) * time.Second
	for _, c := range s.configure {
		c(&cfg)
	}
	s.config = cfg
	app.Services(s)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *SavvyCal { return laravel.ServicesOf[*SavvyCal](ctx) }

func (s *SavvyCal) http() *httpclient.Client {
	c := httpclient.BaseURL(BaseURL).Timeout(s.config.Timeout).AcceptJSON()
	if s.config.Token != "" {
		c = c.Token(s.config.Token)
	}
	return c
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("SavvyCal API error (HTTP %d).", res.Status), Body: body}
		for _, key := range []string{"message", "error"} {
			if m, ok := body[key].(string); ok {
				e.Message = m
				break
			}
		}
		return nil, e
	}
	return body, nil
}

// Get reads a path.
func (s *SavvyCal) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(s.http().Query(query).Get(ctx, path))
}

// Post writes to a path.
func (s *SavvyCal) Post(ctx context.Context, path string, body any) (Result, error) {
	return decode(s.http().JSON(body).Post(ctx, path))
}

// Patch changes at a path.
func (s *SavvyCal) Patch(ctx context.Context, path string, body any) (Result, error) {
	return decode(s.http().JSON(body).Patch(ctx, path))
}

// Delete deletes at a path.
func (s *SavvyCal) Delete(ctx context.Context, path string) error {
	_, err := decode(s.http().Delete(ctx, path))
	return err
}

// Me returns the authenticated user.
func (s *SavvyCal) Me(ctx context.Context) (Result, error) { return s.Get(ctx, "/me", nil) }

// Links lists scheduling links; query: SavvyCal's filters/pagination (limit, after...).
func (s *SavvyCal) Links(ctx context.Context, query url.Values) (Result, error) {
	return s.Get(ctx, "/scheduling-links", query)
}

// Link returns one scheduling link.
func (s *SavvyCal) Link(ctx context.Context, id string) (Result, error) {
	return s.Get(ctx, "/scheduling-links/"+id, nil)
}

// CreateLink creates a scheduling link; slug "" and durationMinutes 0 are left out.
func (s *SavvyCal) CreateLink(ctx context.Context, name, slug string, durationMinutes int) (Result, error) {
	body := map[string]any{"name": name}
	if slug != "" {
		body["slug"] = slug
	}
	if durationMinutes != 0 {
		body["duration_minutes"] = durationMinutes
	}
	return s.Post(ctx, "/scheduling-links", body)
}

// UpdateLink changes any fields of a link.
func (s *SavvyCal) UpdateLink(ctx context.Context, id string, attributes map[string]any) (Result, error) {
	return s.Patch(ctx, "/scheduling-links/"+id, attributes)
}

// DeleteLink deletes a link.
func (s *SavvyCal) DeleteLink(ctx context.Context, id string) error {
	return s.Delete(ctx, "/scheduling-links/"+id)
}

// DuplicateLink copies a link.
func (s *SavvyCal) DuplicateLink(ctx context.Context, id string) (Result, error) {
	return s.Post(ctx, "/scheduling-links/"+id+"/duplicate", map[string]any{})
}

// ToggleLink enables a disabled link, disables an enabled one.
func (s *SavvyCal) ToggleLink(ctx context.Context, id string) (Result, error) {
	return s.Post(ctx, "/scheduling-links/"+id+"/toggle", map[string]any{})
}

// LinkSlots returns a link's open slots. Times are ISO 8601 strings ("" = left out).
func (s *SavvyCal) LinkSlots(ctx context.Context, id, startTime, endTime string) (Result, error) {
	query := url.Values{}
	if startTime != "" {
		query.Set("start_time", startTime)
	}
	if endTime != "" {
		query.Set("end_time", endTime)
	}
	return s.Get(ctx, "/scheduling-links/"+id+"/slots", query)
}

// Events lists events; query: SavvyCal's filters/pagination.
func (s *SavvyCal) Events(ctx context.Context, query url.Values) (Result, error) {
	return s.Get(ctx, "/events", query)
}

// Event returns one event.
func (s *SavvyCal) Event(ctx context.Context, id string) (Result, error) {
	return s.Get(ctx, "/events/"+id, nil)
}

// CreateEvent books an event on a link; startAt is an ISO 8601 timestamp.
func (s *SavvyCal) CreateEvent(ctx context.Context, schedulingLinkID, startAt, name, email string) (Result, error) {
	return s.Post(ctx, "/events", map[string]string{"scheduling_link_id": schedulingLinkID, "start_at": startAt, "name": name, "email": email})
}

// CancelEvent cancels an event.
func (s *SavvyCal) CancelEvent(ctx context.Context, id string) (Result, error) {
	return s.Post(ctx, "/events/"+id+"/cancel", map[string]any{})
}

// Webhooks lists webhooks.
func (s *SavvyCal) Webhooks(ctx context.Context, query url.Values) (Result, error) {
	return s.Get(ctx, "/webhooks", query)
}

// CreateWebhook delivers these event types (event.created, event.canceled...) to url.
func (s *SavvyCal) CreateWebhook(ctx context.Context, url string, events []string) (Result, error) {
	return s.Post(ctx, "/webhooks", map[string]any{"url": url, "events": events})
}

// DeleteWebhook deletes a webhook.
func (s *SavvyCal) DeleteWebhook(ctx context.Context, id string) error {
	return s.Delete(ctx, "/webhooks/"+id)
}
