package httpEncoders

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-kit/kit/endpoint"
	transport "github.com/go-kit/kit/transport/http"
	"github.com/gookit/validate"
	"github.com/gorilla/mux"
	"github.com/dobby-connect/dobby-connect/config"
	"github.com/dobby-connect/dobby-connect/pkg/errors"
	"github.com/dobby-connect/dobby-connect/pkg/httpResponder"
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

func withDefault(s any) ParamTransformerFunc {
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

func decodeWithDefault(value, def string) string {
	if value == "" {
		return def
	}
	return value
}

func DecodePagedQueryRequest(_ context.Context, req *http.Request) (any, error) {
	pathParams := mux.Vars(req)
	queryParams := req.URL.Query()
	out := make(PagedQueryEnvelope)

	// --- Include all path params dynamically
	for k, v := range pathParams {
		out[k] = v
	}

	// --- Default pagination params
	page := paramToInt(decodeWithDefault(queryParams.Get("page"), "1"))
	limit := paramToInt(decodeWithDefault(queryParams.Get("limit"), "16"))
	out["page"] = page
	out["limit"] = limit

	for key, values := range queryParams {
		// skip pagination since we already handled it
		if key == "page" || key == "limit" {
			continue
		}
		// single-value assumption, but can be extended to support multi
		out[key] = values[0]
	}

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
		//log.Printf("Response %v", resp)
		return resp, nil
	}
}

type Transporter interface {
	Post(router *mux.Router, path string, handler endpoint.Endpoint)
	GetWithQuery(router *mux.Router, path string, handler endpoint.Endpoint)
	Put(router *mux.Router, path string, handler endpoint.Endpoint)
	Delete(router *mux.Router, path string, handler endpoint.Endpoint)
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

func (t *transporterImpl) Delete(router *mux.Router, path string, handler endpoint.Endpoint) {
	router.Path(path).Methods(http.MethodOptions, http.MethodDelete).Handler(transport.NewServer(handler, DecodePagedQueryRequest, EncodeResponse, t.options...))
}

func (t *transporterImpl) GetWithQuery(router *mux.Router, path string, handler endpoint.Endpoint) {
	router.Path(path).Methods(http.MethodOptions, http.MethodGet).Handler(transport.NewServer(handler, DecodePagedQueryRequest, EncodeResponse, t.options...))
}

func (t *transporterImpl) Put(router *mux.Router, path string, handler endpoint.Endpoint) {
	router.Path(path).Methods(http.MethodOptions, http.MethodPut).Handler(transport.NewServer(handler, DecodePost, EncodeResponse, t.options...))
}
