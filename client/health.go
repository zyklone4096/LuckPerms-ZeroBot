package client

import (
	"encoding/json"
	"io"

	"github.com/zyklone4096/LuckPerms-ZeroBot/misc"
)

func (c lpClientImpl) Ping() (*misc.HealthResponse, error) {
	request, err := c.request(misc.PathHealth)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result misc.HealthResponse
	err = json.Unmarshal(body, &result)
	return &result, err
}
