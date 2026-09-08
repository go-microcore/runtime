package client // import "go.microcore.dev/runtime/transport/http/client"

import (
	"encoding/json"
	"go.microcore.dev/runtime/errors"
	"fmt"
	"github.com/valyala/fasthttp"
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/transport/http"
	"go.microcore.dev/runtime/transport/http/server"
)

type response struct {
	*fasthttp.Response
}

func (r *response) ParseJSONErrorResponse() error {
	var err server.ErrResponse
	if e := json.Unmarshal(r.Body(), &err); e != nil {
		errors.New(
			defaultResponseErr,
			defaultResponseErr.Error(),
			defaultResponseCode,
		)
	}
	return errors.New(
		http.MapStatusCodeErr[http.StatusCode(r.StatusCode())],
		err.Message,
		err.Code,
	)
}

func ParseJSONResponse[T any](r *response) (T, error) {
	var v T
	if err := json.Unmarshal(r.Body(), &v); err != nil {
		return v, fmt.Errorf("parse json response: %w", err)
	}
	return v, nil
}
