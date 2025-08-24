package ent

import (
	"context"
	"errors"

	"entgo.io/ent/dialect/sql"
)

func (c *Client) Ping(ctx context.Context) error {
	driver, ok := c.driver.(*sql.Driver)
	if !ok {
		return errors.New("invalid driver")
	}
	return driver.DB().PingContext(ctx)
}
