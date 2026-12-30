package kit

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Who may use a route.
type Right string

const (
	Public Right = "public" // no sign-in needed
	Any    Right = "any"    // everybody with an account
	Host   Right = "host"   // people with a home
)

// Route is one line of the API. The types come from the handler, so the page
// with the API and the TypeScript types are made from the same table.
type Route struct {
	Method, Path, Tag, Text string
	Right                   Right
	In, Out                 reflect.Type
	Run                     gin.HandlerFunc
}

type None struct{}
type Done struct {
	OK bool `json:"ok"`
}

var OK = Done{OK: true}

func on[In, Out any](method, path string, right Right, tag, text string, f func(context.Context, In) (Out, error)) Route {
	return Route{Method: method, Path: path, Right: right, Tag: tag, Text: text, In: reflect.TypeFor[In](), Out: reflect.TypeFor[Out](), Run: func(g *gin.Context) {
		var in In
		if err := bind(g, &in); err != nil {
			Fail(g, err)
			return
		}
		out, err := f(g.Request.Context(), in)
		if err != nil {
			Fail(g, err)
			return
		}
		if file, ok := any(out).(File); ok {
			g.Header("Cache-Control", "public, max-age=31536000, immutable")
			g.Data(http.StatusOK, file.Type, file.Bytes)
			return
		}
		g.JSON(http.StatusOK, out)
	}}
}

// File is an answer that is not JSON.
type File struct {
	Type  string `json:"-"`
	Bytes []byte `json:"-"`
}

func Get[In, Out any](path string, r Right, tag, text string, f func(context.Context, In) (Out, error)) Route {
	return on(http.MethodGet, path, r, tag, text, f)
}
func Post[In, Out any](path string, r Right, tag, text string, f func(context.Context, In) (Out, error)) Route {
	return on(http.MethodPost, path, r, tag, text, f)
}
func Put[In, Out any](path string, r Right, tag, text string, f func(context.Context, In) (Out, error)) Route {
	return on(http.MethodPut, path, r, tag, text, f)
}
func Delete[In, Out any](path string, r Right, tag, text string, f func(context.Context, In) (Out, error)) Route {
	return on(http.MethodDelete, path, r, tag, text, f)
}

// bind fills the question from the body, then from the address. The path wins.
func bind(g *gin.Context, in any) error {
	v := reflect.ValueOf(in).Elem()
	if v.Kind() != reflect.Struct {
		return nil
	}
	if g.Request.Method != http.MethodGet && g.Request.ContentLength != 0 {
		if err := json.NewDecoder(g.Request.Body).Decode(in); err != nil {
			return Wrong("", "This request could not be read.")
		}
	}
	query := g.Request.URL.Query()
	for i := range v.NumField() {
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		text := g.Param(name)
		if text == "" && g.Request.Method == http.MethodGet {
			text = strings.Join(query[name], ",")
		}
		if text == "" || len(text) > 400 {
			continue
		}
		switch f := v.Field(i); f.Kind() {
		case reflect.String:
			if err := json.Unmarshal([]byte(strconv.Quote(text)), f.Addr().Interface()); err != nil {
				return Wrong(name, "This could not be read.")
			}
		case reflect.Int:
			n, err := strconv.Atoi(text)
			if err != nil {
				return Wrong(name, "This has to be a number.")
			}
			f.SetInt(int64(n))
		case reflect.Float64:
			n, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return Wrong(name, "This has to be a number.")
			}
			f.SetFloat(n)
		case reflect.Bool:
			f.SetBool(text == "true" || text == "1")
		case reflect.Slice:
			if f.Type().Elem().Kind() == reflect.String {
				parts := strings.Split(text, ",")
				list := reflect.MakeSlice(f.Type(), 0, len(parts))
				for _, p := range parts {
					list = reflect.Append(list, reflect.ValueOf(p).Convert(f.Type().Elem()))
				}
				f.Set(list)
			}
		}
	}
	return nil
}

// Fail answers with words a person can read. What really went wrong stays in the log.
func Fail(g *gin.Context, err error) {
	var f *Fault
	if !errors.As(err, &f) {
		f = &Fault{Code: http.StatusInternalServerError, Message: "Something went wrong here. Please try again."}
		slog.Error("a request failed", "path", g.FullPath(), "error", err)
	}
	g.AbortWithStatusJSON(f.Code, f)
}
