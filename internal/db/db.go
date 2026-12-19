package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	mssql "github.com/microsoft/go-mssqldb"
	"mrp-erp-api/internal/config"
)

func dsn(c config.Database) string {
	host, instance, _ := strings.Cut(c.Host, `\`)
	if c.Port != "" {
		host = net.JoinHostPort(host, c.Port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	q := url.Values{}
	q.Set("database", c.Name)
	q.Set("encrypt", c.Encrypt)
	q.Set("TrustServerCertificate", strconv.FormatBool(c.TrustServerCertificate))
	q.Set("dial timeout", strconv.Itoa(int(c.ConnectTimeout/time.Second)))
	u := url.URL{Scheme: "sqlserver", User: url.UserPassword(c.User, c.Password), Host: host, Path: instance, RawQuery: q.Encode()}
	return u.String()
}

type timedConnector struct {
	driver.Connector
	timeout time.Duration
}

func (c timedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	conn, err := c.Connector.Connect(ctx)
	if err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return conn, err
}

func Open(c config.Database) (*sql.DB, error) {
	connector, err := mssql.NewConnector(dsn(c))
	if err != nil {
		return nil, err
	}
	pool := sql.OpenDB(timedConnector{connector, c.ConnectTimeout})
	pool.SetMaxOpenConns(8)
	pool.SetMaxIdleConns(2)
	pool.SetConnMaxIdleTime(5 * time.Minute)
	return pool, nil
}
