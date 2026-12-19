package db

import (
	"testing"
	"time"

	"github.com/microsoft/go-mssqldb/msdsn"
	"mrp-erp-api/internal/config"
)

func TestDSN(t *testing.T) {
	c := config.Database{
		Host: `192.168.1.190\INSERTNEXO`, Name: "InsERT & MRP", User: "reader",
		Encrypt: "disable", ConnectTimeout: 42 * time.Second,
	}
	got, err := msdsn.Parse(dsn(c))
	if err != nil {
		t.Fatal(err)
	}
	if got.Host != "192.168.1.190" || got.Instance != "INSERTNEXO" || got.Port != 0 ||
		got.User != c.User || got.Password != "" || got.Database != c.Name ||
		got.Encryption != msdsn.EncryptionDisabled || got.DialTimeout != c.ConnectTimeout {
		t.Errorf("unexpected named instance: %s %s %d %v %v", got.Host, got.Instance, got.Port, got.Encryption, got.DialTimeout)
	}
	c.Host, c.Port, c.Password = "wms.local", "1533", "a@:/?#&+%"
	c.Encrypt, c.TrustServerCertificate = "true", true
	got, err = msdsn.Parse(dsn(c))
	if err != nil {
		t.Fatal(err)
	}
	if got.Host != c.Host || got.Instance != "" || got.Port != 1533 || got.Password != c.Password ||
		got.Encryption != msdsn.EncryptionRequired || got.TLSConfig == nil || !got.TLSConfig.InsecureSkipVerify {
		t.Error("host, port, password or TLS options did not round-trip")
	}
}
