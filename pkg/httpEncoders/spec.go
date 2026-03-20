package httpEncoders

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/gookit/validate"
	"github.com/gorilla/mux"
	coreErrors "github.com/dobby-connect/dobby-connect/pkg/errors"
	"github.com/pkg/errors"
)

// HttpRequestParam defines a parameter that can load itself from a request
type HttpRequestParam interface {
	LoadFromHttp(*http.Request) (HttpRequestParam, error)
	Validate(context.Context) coreErrors.Error
	ContextKey() any
}

// with a contract like this, every request contract can define now they load themselves, which allows us to write generic request loaders
func GenericRequestLoader[P HttpRequestParam](ctx context.Context, req *http.Request) (out P, err coreErrors.Error) {
	var e error
	var p HttpRequestParam
	if p, e = (*new(P)).LoadFromHttp(req); e != nil {
		return out, coreErrors.ValidationError[P](errors.Wrapf(e, "failed to load %T from http request", out), p)
	} else if e := p.Validate(context.WithValue(ctx, p.ContextKey(), p)); e != nil {
		return out, e.WithDescription("validation failed for %T", out)
	}
	return p.(P), nil
}

type HttpRequestModal[T HttpRequestParam] struct{}

// Validate
// ordinarily r should be enough, but it might fail to infer the parent type beyond RequestModal[T]
// in that case, loading the real response object via some other means is more reliable
func (r HttpRequestModal[T]) Validate(ctx context.Context) coreErrors.Error {
	// if v := validate.Struct(r); !v.Validate() {
	// 	return coreErrors.ValidationError[T](v.Errors, r)
	// }
	if v := validate.Struct(ctx.Value(r.ContextKey())); !v.Validate() {
		return coreErrors.ValidationError[T](v.Errors, r)
	}
	return nil
}

// ContextKey
// this should be overwritten to produce better results
func (r HttpRequestModal[T]) ContextKey() any {
	var t = new(T)
	return fmt.Sprintf("%T", t)
}

// LoadFromHttp handles the most general case of
func (r HttpRequestModal[T]) LoadFromHttp(req *http.Request) (param HttpRequestParam, err error) {
	t := new(T)
	decoder := json.NewDecoder(req.Body)
	if err = decoder.Decode(t); err != nil {
		return param, errors.Wrapf(err, "failed to load %T as json from http request", t)
	}
	return *t, err
}

// and with that, we can create our HttpRequestParam compliant models like so
// within the domains they are used without the knowledge of anything here
type _t struct{ HttpRequestModal[_t] }
type _t2 struct {
	Name string `json:"name" validate:"required"`
	HttpRequestModal[_t]
}

var _ HttpRequestParam = HttpRequestModal[_t]{}
var _ HttpRequestParam = HttpRequestModal[_t2]{}

func _test() {
	var t = new(_t2)
	t.Name = "test"
}

// or for a real example

// QueryRequest
type QueryRequest struct {
	ID     uuid.NullUUID `json:"id"`
	Query  string        `json:"query"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
	HttpRequestModal[QueryRequest]
}

func applyTransformers(value any, transformers ...ParamTransformerFunc) (out any) {
	if len(transformers) == 0 {
		return value
	}
	out = value
	for i := range transformers {
		out = transformers[i](out)
	}
	return
}

func FromHttpQuery(req *http.Request, queryParam string, transformers ...ParamTransformerFunc) (out any) {
	return applyTransformers(req.URL.Query().Get(queryParam), transformers...)
}

func FromHttpPath(req *http.Request, pathParam string, transformers ...ParamTransformerFunc) (out any) {
	return applyTransformers(mux.Vars(req)[pathParam], transformers...)
}

func paramToNilUUID(s any) any {
	var out = uuid.NullUUID{}
	if s == nil {
		return out
	} else if val, err := uuid.Parse(fmt.Sprint(s)); err == nil {
		out.UUID, out.Valid = val, true
	}
	return out
}

func (r QueryRequest) LoadFromHttp(req *http.Request) (param HttpRequestParam, err error) {
	return QueryRequest{
		ID:     FromHttpPath(req, "id", paramToNilUUID).(uuid.NullUUID),
		Query:  FromHttpQuery(req, "query", withDefault("")).(string),
		Limit:  FromHttpQuery(req, "limit", withDefault(10), paramToInt).(int),
		Offset: FromHttpQuery(req, "offset", withDefault(0), paramToInt).(int),
	}, nil
}
