package kyberswap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/KyberNetwork/tradinglib/pkg/httpclient"
	"github.com/google/go-querystring/query"
	"go.uber.org/zap"
)

type Client struct {
	c       *http.Client
	baseURL string
	auth    auth
	l       *zap.SugaredLogger
}

func New(ctx context.Context, l *zap.SugaredLogger, c *http.Client, baseURL string, opts ...Option) *Client {
	client := &Client{
		c:       c,
		baseURL: baseURL,
		l:       l,
	}

	for i := range opts {
		if opts[i] == nil {
			continue
		}

		opts[i](client)
	}

	if !client.auth.enable {
		return client
	}

	go client.getAccessTokenLoop(ctx)

	return client
}

func (c *Client) GetRoute(ctx context.Context, chain string, q GetRouteQueries) (GetRouteResponse, error) {
	if err := q.Validate(); err != nil {
		return GetRouteResponse{}, err
	}

	queries, err := query.Values(q)
	if err != nil {
		return GetRouteResponse{}, fmt.Errorf("form queries error: %w, data: %+v", err, q)
	}
	url := fmt.Sprintf("%s/%s/api/v1/routes?%s", c.baseURL, chain, queries.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return GetRouteResponse{}, fmt.Errorf("create new request error: %w", err)
	}
	if c.auth.enable {
		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", c.auth.accessToken.Load()))
	}

	var getRouteResp GetRouteResponse
	if _, err := httpclient.DoHTTPRequest( // nolint:bodyclose
		c.c, req, &getRouteResp, httpclient.WithStatusCode(http.StatusOK),
	); err != nil {
		return GetRouteResponse{}, fmt.Errorf("do http request error: %w, url: %s", err, url)
	}

	return getRouteResp, nil
}

func (c *Client) BuildRoute(
	ctx context.Context, chain string, buildRouteReq BuildRouteRequest,
) (BuildRouteResponse, error) {
	reqEncode, err := json.Marshal(buildRouteReq)
	if err != nil {
		return BuildRouteResponse{}, fmt.Errorf("marshal request error: %w, data: %+v", err, buildRouteReq)
	}

	url := fmt.Sprintf("%s/%s/api/v1/route/build", c.baseURL, chain)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(reqEncode))
	if err != nil {
		return BuildRouteResponse{}, fmt.Errorf("create new request error: %w", err)
	}
	if c.auth.enable {
		req.Header.Add("Authorization", "Bearer "+c.auth.accessToken.Load())
	}

	var buildRouteResp BuildRouteResponse
	if _, err := httpclient.DoHTTPRequest( // nolint:bodyclose
		c.c, req, &buildRouteResp, httpclient.WithStatusCode(http.StatusOK),
	); err != nil {
		return BuildRouteResponse{}, fmt.Errorf("do http request error: %w, req: %s, url: %s",
			err, string(reqEncode), url)
	}

	return buildRouteResp, nil
}

func (c *Client) getAccessTokenLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		// make request
		v := make(url.Values)
		v.Add("grant_type", "client_credentials")
		v.Add("client_id", c.auth.clientID)
		v.Add("client_secret", c.auth.clientSecret)
		data := v.Encode()
		log.Println(data)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthURL, bytes.NewBufferString(data))
		if err != nil {
			c.l.Errorw("new get token request error", "err", err)
			continue
		}
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		resp, err := c.c.Do(req)
		if err != nil {
			c.l.Errorw("do get token request error", "err", err)
			continue
		}

		// read response
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			c.l.Errorw("read get token response error", "err", err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			c.l.Errorw("get access token error", "code", resp.Status, "response", string(respBody))
			continue
		}
		var getAccessResp getAccessTokenResponse
		if err := json.Unmarshal(respBody, &getAccessResp); err != nil {
			c.l.Error("unmarshal get access token response error", "err", err, "data", string(respBody))
			continue
		}

		// set new
		c.auth.accessToken.Store(getAccessResp.AccessToken)
		c.l.Infow("new kyberswap access token set", "expire", getAccessResp.ExpiresIn)

		time.Sleep(time.Minute * 50)
	}
}
