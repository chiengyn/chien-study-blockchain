package kyberswap

import "go.uber.org/atomic"

type Option func(c *Client)

func WithAuth(clientID, clientSecret string) Option {
	return func(c *Client) {
		c.auth = auth{
			enable:       true,
			clientID:     clientID,
			clientSecret: clientSecret,

			accessToken: atomic.NewString(""),
		}
	}
}
