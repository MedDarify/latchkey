// Package gateway is the only door from outside. It knows who somebody is,
// passes requests on to the right service, and sends news to open browsers.
package gateway

import (
	"reflect"
	"slices"

	"latchkey/internal/contract"
	"latchkey/internal/demand"
	"latchkey/internal/homes"
	"latchkey/internal/kit"
	"latchkey/internal/money"
	"latchkey/internal/people"
	"latchkey/internal/post"
	"latchkey/internal/trips"
)

// Names of the services, in the order of the health page.
var Names = []string{"people", "homes", "trips", "money", "post", "demand"}

// table asks every service for its routes. Nothing is written down twice.
func table() map[string][]kit.Route {
	return map[string][]kit.Route{
		"people": (*people.Service)(nil).Routes(),
		"homes":  (*homes.Service)(nil).Routes(),
		"trips":  (*trips.Service)(nil).Routes(),
		"money":  (*money.Service)(nil).Routes(),
		"post":   (*post.Service)(nil).Routes(),
		"demand": (*demand.Service)(nil).Routes(),
	}
}

type Health struct {
	Version  string          `json:"version"`
	Services []ServiceHealth `json:"services"`
	Traces   string          `json:"traces"`
}
type ServiceHealth struct {
	Name string `json:"name"`
	Up   bool   `json:"up"`
	Ms   int    `json:"ms"`
}

// described are all routes as a browser sees them: signing in gives back the
// person, because the pass itself goes into the cookie.
func described() []kit.Route {
	out := []kit.Route{}
	t := table()
	for _, name := range Names {
		for _, r := range t[name] {
			if r.Out == reflect.TypeFor[people.Pass]() {
				r.Out = reflect.TypeFor[contract.Me]()
			}
			out = append(out, r)
		}
	}
	return append(out,
		kit.Route{Method: "DELETE", Path: "/session", Tag: "People", Text: "Sign out", Right: kit.Public, In: reflect.TypeFor[kit.None](), Out: reflect.TypeFor[kit.Done]()},
		kit.Route{Method: "GET", Path: "/health", Tag: "System", Text: "Are all services well?", Right: kit.Public, In: reflect.TypeFor[kit.None](), Out: reflect.TypeFor[Health]()},
	)
}

func tags(routes []kit.Route) []string {
	out := []string{}
	for _, r := range routes {
		if !slices.Contains(out, r.Tag) {
			out = append(out, r.Tag)
		}
	}
	return out
}
