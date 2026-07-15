package config

import "testing"

func TestDatabaseDSNEscapesCredentialsAndDatabaseName(t *testing.T) {
	got := DatabaseDSN(Config{Database: ConfigDatabase{
		User:     "user@example.com",
		Password: "p@ss/word?&=#",
		Host:     "db.example",
		Port:     "5432",
		DbName:   "procurement db",
	}})
	want := "postgres://user%40example.com:p%40ss%2Fword%3F&=%23@db.example:5432/procurement%20db?sslmode=disable"
	if got != want {
		t.Fatalf("DatabaseDSN() = %q, want %q", got, want)
	}
}

func TestDatabaseDSNEscapesIPv6Host(t *testing.T) {
	got := DatabaseDSN(Config{Database: ConfigDatabase{
		User:     "user",
		Password: "password",
		Host:     "2001:db8::1",
		Port:     "5432",
		DbName:   "db",
	}})
	want := "postgres://user:password@[2001:db8::1]:5432/db?sslmode=disable"
	if got != want {
		t.Fatalf("DatabaseDSN() = %q, want %q", got, want)
	}
}
