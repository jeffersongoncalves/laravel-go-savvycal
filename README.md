![Laravel Go SavvyCal](banners/laravel-go-savvycal.png)

# Laravel Go SavvyCal

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-savvycal?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-savvycal/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-savvycal/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-savvycal/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-savvycal?style=flat-square)](LICENSE.md)

SavvyCal API client for [Laravel for Go](https://go.laravel.com): account, scheduling links (CRUD, duplicate, toggle, slots), events (list, create, cancel) and webhooks.

Go port of [jeffersongoncalves/laravel-savvycal](https://github.com/jeffersongoncalves/laravel-savvycal). A refused call is a `*savvycal.APIError` with the status, the body's `message` (or `error`) and the whole body.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-savvycal
```

```go
import savvycal "github.com/jeffersongoncalves/laravel-go-savvycal"

laravel.Options{
	Packages: []laravel.Package{savvycal.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `SAVVYCAL_API_KEY` | | Personal access token |
| `SAVVYCAL_TIMEOUT` | `8` | Seconds |

## Usage

```go
cal := savvycal.From(r)

me, err := cal.Me(r)
links, err := cal.Links(r, url.Values{"limit": {"20"}})
link, err := cal.CreateLink(r, "Intro call", "", 30) // slug "" and duration 0 are left out
cal.UpdateLink(r, "link_1", map[string]any{"name": "Chat"})
cal.ToggleLink(r, "link_1")
slots, err := cal.LinkSlots(r, "link_1", "2026-12-01T00:00:00Z", "")

event, err := cal.CreateEvent(r, "link_1", "2026-12-02T14:00:00Z", "Ana", "ana@x.test")
cal.CancelEvent(r, "evt_1")

cal.CreateWebhook(r, "https://app.test/hook", []string{"event.created", "event.canceled"})
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
