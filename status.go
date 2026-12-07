package rendobar

import (
	"context"
	"fmt"
)

// Status returns whether Rendobar is up: an overall state and one entry per
// product. Public: needs no API key. Updated at most once a minute. The same
// information is on Page. The per-component route is not wrapped: it answers
// 503 for a degraded component, built for uptime monitors, and this carries
// every component.
func (c *Client) Status(ctx context.Context) (*ServiceStatus, error) {
	if c.confErr != nil {
		return nil, c.confErr
	}
	var res struct {
		Data *ServiceStatus `json:"data"`
	}
	if err := c.getJSON(ctx, "/status", nil, &res); err != nil {
		return nil, err
	}
	if res.Data == nil {
		return nil, fmt.Errorf("rendobar: the response from GET /status has no data")
	}
	return res.Data, nil
}
