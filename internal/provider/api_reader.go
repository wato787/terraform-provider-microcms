package provider

import (
	"context"
	"errors"
	"net/http"

	"github.com/wato787/terraform-provider-microcms/internal/client"
)

// Data sources cannot call write methods through this interface.
type apiReader interface {
	ListAPIs(context.Context) ([]client.API, error)
	GetSchema(context.Context, string) (client.Schema, error)
}

var errMissing = errors.New("API not found")

// Resource refresh must confirm absence with a second 404 before dropping state.
// A data source can report a missing list entry without requesting its schema.
type missingPolicy int

const (
	confirmMissing missingPolicy = iota
	requireListed
)

func lookupAPI(ctx context.Context, api apiReader, id string, policy missingPolicy) (apiModel, error) {
	var zero apiModel
	list, err := api.ListAPIs(ctx)
	if err != nil {
		return zero, err
	}
	var match *client.API
	for i := range list {
		if list[i].Endpoint == id {
			if match != nil {
				return zero, errors.New("duplicate endpoint in API list")
			}
			match = &list[i]
		}
	}
	if match == nil && policy == requireListed {
		return zero, errMissing
	}
	s, err := api.GetSchema(ctx, id)
	if err != nil {
		var status *client.HTTPError
		if match == nil && errors.As(err, &status) && status.StatusCode == http.StatusNotFound {
			return zero, errMissing
		}
		return zero, err
	}
	if match == nil {
		return zero, errors.New("API list and detail disagree; retry after checking the endpoint")
	}
	return fromDefinition(client.Definition{API: *match, Schema: s})
}
