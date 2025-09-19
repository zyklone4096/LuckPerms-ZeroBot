package client

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

type lpClientImpl struct {
	Base string
	Auth *string

	client http.Client
}

func (c lpClientImpl) request(path string) (*http.Request, error) {
	result, err := url.JoinPath(c.Base, path)
	if err != nil {
		return nil, err
	}

	req := http.Request{}
	parse, _ := url.ParseRequestURI(result)
	req.URL = parse
	if c.Auth != nil {
		req.Header.Set("Authorization", "Bearer "+*c.Auth)
	}

	return &req, nil
}

func (c lpClientImpl) formatHttpError(resp *http.Response) error {
	return errors.New(fmt.Sprintf("remote responded %d: %s", resp.StatusCode, resp.Status))
}
