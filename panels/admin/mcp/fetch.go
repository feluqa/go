package mcp

import (
	"context"
	"net/http"
	"time"

	"go.feluqa.numerimondes.com/panels/admin/internal/netguard"
)

var publicOnlyClient = netguard.Client(30*time.Second, nil)

// PublicOnlyFetch is a FetchRemote that reaches only public addresses, for
// Config.FetchRemote: loopback, private, link-local, CGNAT and reserved ranges are refused.
func PublicOnlyFetch(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return publicOnlyClient.Do(req)
}
