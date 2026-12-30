package gateway

import (
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"latchkey/internal/contract"
	"latchkey/internal/core/key"
	"latchkey/internal/core/refund"
	"latchkey/internal/kit"
)

type object = map[string]any

var param = regexp.MustCompile(`:(\w+)`)

// enums are texts with only a few possible values.
var enums = map[reflect.Type][]string{
	reflect.TypeFor[contract.TripState]():  {"ASKED", "HELD", "CONFIRMED", "DONE", "DECLINED", "EXPIRED", "CANCELLED", "BLOCKED"},
	reflect.TypeFor[contract.ShareState](): {"OPEN", "PAID", "BACK", "RELEASED"},
	reflect.TypeFor[key.State]():           {"EARLY", "READY", "OVER"},
	reflect.TypeFor[refund.Policy]():       {"FLEXIBLE", "MEDIUM", "FIRM"},
}

// spec writes the OpenAPI description from the route table. It cannot be out
// of date, because the routes themselves come from the same table.
func spec() object {
	s := &schemas{all: object{}}
	paths, routes := object{}, described()
	fault := object{"description": "What went wrong, in words", "content": object{"application/json": object{"schema": s.of(reflect.TypeFor[kit.Fault]())}}}
	for _, r := range routes {
		answers := object{"200": object{"description": "OK", "content": object{"application/json": object{"schema": s.of(r.Out)}}}, "400": fault}
		op := object{"tags": []string{r.Tag}, "summary": r.Text, "responses": answers}
		switch r.Right {
		case kit.Public:
			op["security"] = []any{}
		case kit.Host:
			answers["403"] = fault
			fallthrough
		default:
			answers["401"] = fault
		}
		params, inPath := []object{}, map[string]bool{}
		for _, m := range param.FindAllStringSubmatch(r.Path, -1) {
			inPath[m[1]] = true
			params = append(params, object{"name": m[1], "in": "path", "required": true, "schema": object{"type": "string"}})
		}
		if len(inPath) > 0 {
			answers["404"] = fault
		}
		if r.In.NumField() > 0 && r.Method == http.MethodGet {
			for f := range fields(r.In) {
				if !inPath[f.name] {
					params = append(params, object{"name": f.name, "in": "query", "schema": s.of(f.kind)})
				}
			}
		} else if r.In.NumField() > len(inPath) {
			op["requestBody"] = object{"content": object{"application/json": object{"schema": s.of(r.In)}}}
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		path := "/api" + param.ReplaceAllString(r.Path, "{$1}")
		if paths[path] == nil {
			paths[path] = object{}
		}
		paths[path].(object)[strings.ToLower(r.Method)] = op
	}
	paths["/api/live"] = object{"get": object{"tags": []string{"System"}, "summary": "Every change as it happens (server-sent events)", "security": []any{}, "responses": object{"200": object{"description": "A stream of news", "content": object{"text/event-stream": object{"schema": s.of(reflect.TypeFor[contract.News]())}}}}}}
	list := []object{}
	for _, t := range tags(routes) {
		list = append(list, object{"name": t})
	}
	return object{
		"openapi": "3.0.3",
		"info":    object{"title": "Latchkey", "version": "1.0.0", "description": "Homes to rent across Morocco. Money is in centimes (12000 is 120 MAD), days look like 2027-03-14. Sign in with POST /api/session, the cookie does the rest."},
		"tags":    list, "paths": paths, "security": []object{{"cookie": []string{}}},
		"components": object{"schemas": s.all, "securitySchemes": object{"cookie": object{"type": "apiKey", "in": "cookie", "name": cookie}}},
	}
}

type member struct {
	name     string
	kind     reflect.Type
	optional bool
}

// fields walks over the parts of a struct that people can see, also the ones of embedded structs.
func fields(t reflect.Type) func(func(member) bool) {
	return func(yield func(member) bool) {
		for i := range t.NumField() {
			f := t.Field(i)
			name, rest, _ := strings.Cut(f.Tag.Get("json"), ",")
			if f.Anonymous && name == "" {
				for m := range fields(f.Type) {
					if !yield(m) {
						return
					}
				}
				continue
			}
			if name == "" || name == "-" {
				continue
			}
			if !yield(member{name, f.Type, strings.Contains(rest, "omitempty")}) {
				return
			}
		}
	}
}

// names gives every type a name of its own. Two services may both have a "Start";
// the second one gets its package in front. Types that look the same share a name.
type names struct{ of map[string]reflect.Type }

func (n *names) name(t reflect.Type) (string, bool) {
	name := t.Name()
	for {
		old, ok := n.of[name]
		if !ok {
			if n.of == nil {
				n.of = map[string]reflect.Type{}
			}
			n.of[name] = t
			return name, true
		}
		if old == t || old.ConvertibleTo(t) {
			return name, false
		}
		pkg := t.PkgPath()[strings.LastIndex(t.PkgPath(), "/")+1:]
		name = strings.ToUpper(pkg[:1]) + pkg[1:] + name
	}
}

type schemas struct {
	names
	all object
}

func (s *schemas) of(t reflect.Type) object {
	switch {
	case t == reflect.TypeFor[time.Time]():
		return object{"type": "string", "format": "date-time"}
	case t == reflect.TypeFor[[]byte]():
		return object{"type": "string", "format": "byte"}
	case enums[t] != nil:
		return object{"type": "string", "enum": enums[t]}
	}
	switch t.Kind() {
	case reflect.Pointer:
		in := s.of(t.Elem())
		if in["$ref"] != nil {
			return object{"allOf": []object{in}, "nullable": true}
		}
		in["nullable"] = true
		return in
	case reflect.Slice:
		return object{"type": "array", "items": s.of(t.Elem())}
	case reflect.Map:
		return object{"type": "object", "additionalProperties": s.of(t.Elem())}
	case reflect.String:
		return object{"type": "string"}
	case reflect.Bool:
		return object{"type": "boolean"}
	case reflect.Int, reflect.Int64:
		return object{"type": "integer"}
	case reflect.Float64:
		return object{"type": "number"}
	}
	if t == reflect.TypeFor[kit.File]() {
		return object{"type": "string", "format": "binary"}
	}
	name, fresh := s.name(t)
	if fresh {
		props, need := object{}, []string{}
		for f := range fields(t) {
			props[f.name] = s.of(f.kind)
			if !f.optional {
				need = append(need, f.name)
			}
		}
		one := object{"type": "object", "properties": props}
		if len(need) > 0 {
			one["required"] = need
		}
		s.all[name] = one
	}
	return object{"$ref": "#/components/schemas/" + name}
}

// Types writes the same shapes as TypeScript, for the web app.
func Types() string {
	n, texts := names{}, map[string]string{}
	var of func(t reflect.Type) string
	of = func(t reflect.Type) string {
		switch {
		case t == reflect.TypeFor[time.Time](), t == reflect.TypeFor[[]byte]():
			return "string"
		case enums[t] != nil:
			texts[t.Name()] = "export type " + t.Name() + ` = "` + strings.Join(enums[t], `" | "`) + "\";\n"
			return t.Name()
		}
		switch t.Kind() {
		case reflect.Pointer:
			return of(t.Elem()) + " | null"
		case reflect.Slice:
			return of(t.Elem()) + "[]"
		case reflect.Map:
			return "Record<string, " + of(t.Elem()) + ">"
		case reflect.String:
			return "string"
		case reflect.Bool:
			return "boolean"
		case reflect.Int, reflect.Int64, reflect.Float64:
			return "number"
		}
		name, fresh := n.name(t)
		if fresh {
			b := strings.Builder{}
			b.WriteString("export type " + name + " = {\n")
			for f := range fields(t) {
				mark := ""
				if f.optional {
					mark = "?"
				}
				b.WriteString("  " + f.name + mark + ": " + of(f.kind) + ";\n")
			}
			b.WriteString("};\n")
			texts[name] = b.String()
		}
		return name
	}
	for _, r := range described() {
		if r.In.NumField() > 0 {
			of(r.In)
		}
		if r.Out.Kind() != reflect.Struct || r.Out.NumField() > 0 && r.Out != reflect.TypeFor[kit.File]() {
			of(r.Out)
		}
	}
	of(reflect.TypeFor[contract.News]())
	of(reflect.TypeFor[kit.Fault]())
	all := []string{}
	for name := range texts {
		all = append(all, name)
	}
	slices.Sort(all)
	out := strings.Builder{}
	out.WriteString("// Written by \"go run ./cmd/types\" from the Go contract. Do not edit.\n")
	for _, name := range all {
		out.WriteString("\n" + texts[name])
	}
	return out.String()
}

func docs(api *gin.RouterGroup) {
	text := spec()
	api.GET("/openapi.json", func(g *gin.Context) { g.JSON(http.StatusOK, text) })
	page := ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/api/openapi.json"), ginSwagger.DefaultModelsExpandDepth(0))
	api.GET("/docs/*any", func(g *gin.Context) {
		if g.Param("any") == "/" || g.Param("any") == "" {
			g.Redirect(http.StatusFound, "/api/docs/index.html")
			return
		}
		page(g)
	})
}
