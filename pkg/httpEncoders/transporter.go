package httpEncoders

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"

	"github.com/go-kit/kit/endpoint"
	transport "github.com/go-kit/kit/transport/http"
	"github.com/gookit/validate"
	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpResponder"
	"github.com/mitchellh/mapstructure"
)

func DecodePost(_ context.Context, r *http.Request) (request interface{}, err error) {
	var params interface{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		return nil, err
	}
	return params, nil
}

type ParamTransformerFunc func(any) any

func withDefaut(s any) ParamTransformerFunc {
	return func(val any) any {
		if val == nil {
			return s
		}
		return val
	}
}

func paramToInt(s any) any {
	if s == nil {
		return nil
	} else if val, err := strconv.ParseInt(fmt.Sprint(s), 10, 64); err == nil {
		return val
	}
	return nil
}

type PagedQueryEnvelope map[string]any

func (e *PagedQueryEnvelope) FromQuery(queryReader func(string) string, name string, transformers ...ParamTransformerFunc) {
	var val string
	if val = queryReader(name); val != "" {
		e.ApplyTransformers(name, val, transformers...)
	} else {
		e.ApplyTransformers(name, nil, transformers...)
	}
}

func (e *PagedQueryEnvelope) ApplyTransformers(name string, value any, transformers ...ParamTransformerFunc) {
	if len(transformers) == 0 {
		(*e)[utils.ToTitle(name)] = value
		return
	}
	out := value
	for i := range transformers {
		out = transformers[i](out)
	}
	if out == nil {
		return
	}
	(*e)[utils.ToTitle(name)] = out
}

func (e *PagedQueryEnvelope) FromPath(pathParams map[string]string, name string, transformers ...ParamTransformerFunc) {
	if len(pathParams) == 0 {
		e.ApplyTransformers(name, nil, transformers...)
	} else if val, ok := pathParams[name]; ok && val != "" {
		e.ApplyTransformers(name, val, transformers...)
	} else {
		e.ApplyTransformers(name, nil, transformers...)
	}
}

func DecodePagedQueryRequest(_ context.Context, req *http.Request) (request any, err error) {
	pathParams := mux.Vars(req)
	query := pathParams["query"]
	queryParams := req.URL.Query()
	var out PagedQueryEnvelope = map[string]any{"Query": query}
	// -- path params
	out.FromPath(pathParams, "id")
	// -- query Params
	out.FromQuery(queryParams.Get, "page", withDefaut(1), paramToInt)
	out.FromQuery(queryParams.Get, "limit", withDefaut(16), paramToInt)
	out.FromQuery(queryParams.Get, "reference")
	out.FromQuery(queryParams.Get, "siteId")
	out.FromQuery(queryParams.Get, "activityId")
	out.FromQuery(queryParams.Get, "startDate")
	out.FromQuery(queryParams.Get, "endDate")
	out.FromQuery(queryParams.Get, "status")
	out.FromQuery(queryParams.Get, "name")
	out.FromQuery(queryParams.Get, "email")
	out.FromQuery(queryParams.Get, "trackingNumber")
	out.FromQuery(queryParams.Get, "brn")
	out.FromQuery(queryParams.Get, "utbLicenseNumber")
	return out, nil
}

func EncodeResponse(ctx context.Context, writer http.ResponseWriter, response interface{}) error {
	return httpResponder.Encode(ctx, writer, response)
}

type EndpointHandlerFunc[HandlerRequest any, HandlerResponse any] func(ctx context.Context, req HandlerRequest) (res HandlerResponse, err errors.Error)

func EndpointHandler[HandlerRequest any, HandlerResponse any](handler EndpointHandlerFunc[HandlerRequest, HandlerResponse]) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		var req HandlerRequest
		if err := mapstructure.Decode(request, &req); err != nil {
			return nil, err
		} else if v := validate.Struct(req); !v.Validate() {
			return errors.ValidationError[HandlerRequest](v.Errors, req), nil
		}
		resp, err := handler(ctx, req)
		if err != nil {
			return err, nil
		}
		log.Printf("Response %v", resp)
		return resp, nil
	}
}

type Transporter interface {
	Post(router *mux.Router, path string, handler endpoint.Endpoint)
	GetWithQuery(router *mux.Router, path string, handler endpoint.Endpoint)
	Put(router *mux.Router, path string, handler endpoint.Endpoint)
}

func NewTransport(config *config.Config, options ...transport.ServerOption) *transporterImpl {
	return &transporterImpl{
		options: options,
		config:  config,
	}
}

type transporterImpl struct {
	// server *transport.Server
	config  *config.Config
	options []transport.ServerOption
}

func (t *transporterImpl) Post(router *mux.Router, path string, handler endpoint.Endpoint) {
	router.Path(path).Methods(http.MethodOptions, http.MethodPost).Handler(transport.NewServer(handler, DecodePost, EncodeResponse, t.options...))
}

func (t *transporterImpl) GetWithQuery(router *mux.Router, path string, handler endpoint.Endpoint) {
	router.Path(path).Methods(http.MethodOptions, http.MethodGet).Handler(transport.NewServer(handler, DecodePagedQueryRequest, EncodeResponse, t.options...))
}

func (t *transporterImpl) Put(router *mux.Router, path string, handler endpoint.Endpoint) {
	router.Path(path).Methods(http.MethodOptions, http.MethodPut).Handler(transport.NewServer(handler, DecodePost, EncodeResponse, t.options...))
}
