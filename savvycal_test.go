package savvycal_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	savvycal "github.com/jeffersongoncalves/laravel-go-savvycal"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{savvycal.New()}},
		laraveltest.Env(map[string]string{"SAVVYCAL_API_KEY": "pt_secret"}))
	return client, httpclienttest.New(client)
}

func TestCallsTheAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"id": "link_1"}))
	ctx := client.Context()
	cal := savvycal.From(ctx)
	for _, err := range []error{
		second(cal.CreateLink(ctx, "Intro call", "", 30)),
		second(cal.UpdateLink(ctx, "link_1", map[string]any{"name": "Chat"})),
		second(cal.LinkSlots(ctx, "link_1", "2026-12-01T00:00:00Z", "")),
		second(cal.Events(ctx, url.Values{"limit": {"10"}})),
		second(cal.CreateWebhook(ctx, "https://app.test/hook", []string{"event.created"})),
		cal.DeleteLink(ctx, "link_1"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.savvycal.com/v1/scheduling-links" || sent[0].Header.Get("Authorization") != "Bearer pt_secret" ||
		!sameJSON(sent[0].Body, `{"name":"Intro call","duration_minutes":30}`) {
		t.Errorf("create = %s %s %v", sent[0].URL, sent[0].Body, sent[0].Header)
	}
	if sent[1].Method != "PATCH" {
		t.Errorf("update = %s", sent[1].Method)
	}
	if sent[2].URL != "https://api.savvycal.com/v1/scheduling-links/link_1/slots?start_time=2026-12-01T00%3A00%3A00Z" {
		t.Errorf("slots = %s", sent[2].URL)
	}
	if sent[3].URL != "https://api.savvycal.com/v1/events?limit=10" {
		t.Errorf("events = %s", sent[3].URL)
	}
	if !sameJSON(sent[4].Body, `{"url":"https://app.test/hook","events":["event.created"]}`) {
		t.Errorf("webhook = %s", sent[4].Body)
	}
	if sent[5].Method != "DELETE" {
		t.Errorf("delete = %s", sent[5].Method)
	}
}

func second(_ savvycal.Result, err error) error { return err }

func TestReturnsAPIErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"message": "Not found"}).WithStatus(404))
	ctx := client.Context()
	var api *savvycal.APIError
	if _, err := savvycal.From(ctx).Event(ctx, "evt_x"); !errors.As(err, &api) || api.Status != 404 || api.Message != "Not found" {
		t.Errorf("event = %v", err)
	}
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}
