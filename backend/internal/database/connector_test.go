package database

import (
	"testing"

	"database-sync/internal/model"

	"github.com/google/uuid"
)

func makeConn(driverType, host string, port int, ssl bool) *model.DatabaseConnection {
	return &model.DatabaseConnection{
		ID:           uuid.New(),
		Type:         driverType,
		Host:         host,
		Port:         port,
		Username:     "testuser",
		DatabaseName: "testdb",
		SSLEnabled:   ssl,
	}
}

func TestMySQLDSN(t *testing.T) {
	d := &mysqlDriver{}
	conn := makeConn("mysql", "db.example.com", 3306, false)
	dsn := d.DSN(conn, "secret")
	want := "testuser:secret@tcp(db.example.com:3306)/testdb?timeout=5s&tls=false"
	if dsn != want {
		t.Fatalf("MySQL DSN:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestMySQLDSNWithSSL(t *testing.T) {
	d := &mysqlDriver{}
	conn := makeConn("mysql", "db.example.com", 3306, true)
	dsn := d.DSN(conn, "secret")
	want := "testuser:secret@tcp(db.example.com:3306)/testdb?timeout=5s&tls=true"
	if dsn != want {
		t.Fatalf("MySQL DSN with SSL:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestPostgresDSN(t *testing.T) {
	d := &postgresDriver{}
	conn := makeConn("postgresql", "pg.example.com", 5432, false)
	dsn := d.DSN(conn, "secret")
	want := "postgres://testuser:secret@pg.example.com:5432/testdb?sslmode=disable&connect_timeout=5"
	if dsn != want {
		t.Fatalf("Postgres DSN:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestPostgresDSNWithSSL(t *testing.T) {
	d := &postgresDriver{}
	conn := makeConn("postgresql", "pg.example.com", 5432, true)
	dsn := d.DSN(conn, "secret")
	want := "postgres://testuser:secret@pg.example.com:5432/testdb?sslmode=require&connect_timeout=5"
	if dsn != want {
		t.Fatalf("Postgres DSN with SSL:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestMongoDSN(t *testing.T) {
	d := &mongoDriver{}
	conn := makeConn("mongodb", "mongo.example.com", 27017, false)
	dsn := d.DSN(conn, "secret")
	want := "mongodb://testuser:secret@mongo.example.com:27017"
	if dsn != want {
		t.Fatalf("Mongo DSN:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestMongoDSNWithSSL(t *testing.T) {
	d := &mongoDriver{}
	conn := makeConn("mongodb", "mongo.example.com", 27017, true)
	dsn := d.DSN(conn, "secret")
	want := "mongodb://testuser:secret@mongo.example.com:27017/?tls=true"
	if dsn != want {
		t.Fatalf("Mongo DSN with SSL:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestSQLiteDSN(t *testing.T) {
	d := &sqliteDriver{}
	conn := &model.DatabaseConnection{
		DatabaseName: "/data/mydb.sqlite",
	}
	dsn := d.DSN(conn, "ignored")
	want := "/data/mydb.sqlite"
	if dsn != want {
		t.Fatalf("SQLite DSN:\ngot:  %s\nwant: %s", dsn, want)
	}
}

func TestGetDriverValid(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"mysql", true},
		{"postgresql", true},
		{"mongodb", true},
		{"sqlite", true},
	}
	for _, tt := range tests {
		d := GetDriver(tt.name)
		if tt.want && d == nil {
			t.Fatalf("GetDriver(%q) returned nil", tt.name)
		}
	}
}

func TestGetDriverInvalid(t *testing.T) {
	d := GetDriver("oracle")
	if d != nil {
		t.Fatal("GetDriver('oracle') should return nil")
	}
}
