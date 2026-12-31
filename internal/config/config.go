package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Token        string
	QueryTimeout time.Duration
	Location     *time.Location
	Nexo, WMS    Database
	NexoWriter   NexoWriter
}

type NexoWriter struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

func (n NexoWriter) Enabled() bool {
	return n.BaseURL != ""
}

type Database struct {
	Host, Port, Name, User, Password string
	Encrypt                          string
	TrustServerCertificate           bool
	ConnectTimeout                   time.Duration
}

func Load() (Config, error) {
	c := Config{Token: os.Getenv("API_TOKEN")}
	if c.Token == "" || strings.ContainsAny(c.Token, " \r\n\t") {
		return c, fmt.Errorf("API_TOKEN must be non-empty without whitespace")
	}
	var err error
	c.Location, err = time.LoadLocation(value("TIMEZONE", "Europe/Warsaw"))
	if err != nil {
		return c, fmt.Errorf("invalid TIMEZONE")
	}
	c.QueryTimeout, err = timeout("QUERY_TIMEOUT_SECONDS")
	if err != nil {
		return c, err
	}
	c.Nexo, err = database("NEXO_MSSQL_")
	if err != nil {
		return c, err
	}
	c.WMS, err = database("WMS_MSSQL_")
	if err != nil {
		return c, err
	}
	c.NexoWriter, err = nexoWriter()
	return c, err
}

func nexoWriter() (NexoWriter, error) {
	baseURL := strings.TrimSpace(os.Getenv("NEXO_WRITER_BASE_URL"))
	apiKey := os.Getenv("NEXO_WRITER_API_KEY")

	timeoutVal, err := timeout("NEXO_WRITER_TIMEOUT_SECONDS")
	if err != nil {
		return NexoWriter{}, err
	}

	if baseURL == "" && apiKey == "" {
		return NexoWriter{Timeout: timeoutVal}, nil
	}
	if baseURL == "" || apiKey == "" {
		return NexoWriter{}, fmt.Errorf("NEXO_WRITER_BASE_URL and NEXO_WRITER_API_KEY must both be set or both empty")
	}
	if strings.ContainsAny(apiKey, " \r\n\t") {
		return NexoWriter{}, fmt.Errorf("NEXO_WRITER_API_KEY must not contain whitespace")
	}

	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return NexoWriter{}, fmt.Errorf("invalid NEXO_WRITER_BASE_URL")
	}

	return NexoWriter{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Timeout: timeoutVal,
	}, nil
}

func database(prefix string) (Database, error) {
	d := Database{
		Host:     os.Getenv(prefix + "HOST"),
		Port:     os.Getenv(prefix + "PORT"),
		Name:     os.Getenv(prefix + "DATABASE"),
		User:     os.Getenv(prefix + "USER"),
		Password: os.Getenv(prefix + "PASSWORD"),
		Encrypt:  strings.ToLower(value(prefix+"ENCRYPT", "disable")),
	}
	host, instance, named := strings.Cut(d.Host, `\`)
	if host == "" || strings.ContainsAny(host, "/ \t") || (named && (instance == "" || strings.ContainsAny(instance, `\/`) || d.Port != "")) {
		return d, fmt.Errorf("invalid %sHOST or port specified for named instance", prefix)
	}
	if d.Port != "" {
		if port, err := strconv.ParseUint(d.Port, 10, 16); err != nil || port == 0 {
			return d, fmt.Errorf("invalid %sPORT", prefix)
		}
	}
	if d.Name == "" || d.User == "" {
		return d, fmt.Errorf("%sDATABASE and %sUSER required", prefix, prefix)
	}
	switch d.Encrypt {
	case "true", "false", "disable":
	default:
		return d, fmt.Errorf("invalid %sENCRYPT", prefix)
	}
	var err error
	d.TrustServerCertificate, err = strconv.ParseBool(value(prefix+"TRUST_SERVER_CERTIFICATE", "false"))
	if err != nil {
		return d, fmt.Errorf("invalid %sTRUST_SERVER_CERTIFICATE", prefix)
	}
	d.ConnectTimeout, err = timeout(prefix + "CONNECT_TIMEOUT_SECONDS")
	return d, err
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func timeout(key string) (time.Duration, error) {
	seconds, err := strconv.ParseInt(value(key, "180"), 10, 32)
	if err != nil || seconds <= 0 {
		return 0, fmt.Errorf("invalid %s: expected positive seconds", key)
	}
	return time.Duration(seconds) * time.Second, nil
}
