package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"time"

	"database-sync/internal/model"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/mattn/go-sqlite3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Driver defines the interface for database-specific operations.
type Driver interface {
	DSN(conn *model.DatabaseConnection, password string) string
	Ping(ctx context.Context, dsn string) error
	Tables(ctx context.Context, dsn string) ([]string, error)
	Columns(ctx context.Context, dsn string, table string) ([]ColumnInfo, error)
}

type ColumnInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type mysqlDriver struct{}
type postgresDriver struct{}
type mongoDriver struct{}
type sqliteDriver struct{}

func (d *mysqlDriver) DSN(conn *model.DatabaseConnection, password string) string {
	ssl := "false"
	if conn.SSLEnabled {
		ssl = "true"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=5s&tls=%s",
		conn.Username, password, conn.Host, conn.Port, conn.DatabaseName, ssl)
}

func (d *mysqlDriver) Ping(ctx context.Context, dsn string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("mysql open: %w", err)
	}
	defer db.Close()
	return db.PingContext(ctx)
}

func (d *mysqlDriver) Tables(ctx context.Context, dsn string) ([]string, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql open: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx,
		"SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE() ORDER BY table_name")
	if err != nil {
		return nil, fmt.Errorf("mysql tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func (d *mysqlDriver) Columns(ctx context.Context, dsn string, table string) ([]ColumnInfo, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql open: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx,
		"SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? ORDER BY ordinal_position", table)
	if err != nil {
		return nil, fmt.Errorf("mysql columns: %w", err)
	}
	defer rows.Close()

	var cols []ColumnInfo
	for rows.Next() {
		var c ColumnInfo
		if err := rows.Scan(&c.Name, &c.Type); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func (d *postgresDriver) DSN(conn *model.DatabaseConnection, password string) string {
	sslmode := "disable"
	if conn.SSLEnabled {
		sslmode = "require"
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s&connect_timeout=5",
		conn.Username, password, conn.Host, conn.Port, conn.DatabaseName, sslmode)
}

func (d *postgresDriver) Ping(ctx context.Context, dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("postgres open: %w", err)
	}
	defer db.Close()
	return db.PingContext(ctx)
}

func (d *postgresDriver) Tables(ctx context.Context, dsn string) ([]string, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres open: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx,
		"SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name")
	if err != nil {
		return nil, fmt.Errorf("postgres tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func (d *postgresDriver) Columns(ctx context.Context, dsn string, table string) ([]ColumnInfo, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres open: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx,
		"SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1 ORDER BY ordinal_position", table)
	if err != nil {
		return nil, fmt.Errorf("postgres columns: %w", err)
	}
	defer rows.Close()

	var cols []ColumnInfo
	for rows.Next() {
		var c ColumnInfo
		if err := rows.Scan(&c.Name, &c.Type); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func (d *mongoDriver) DSN(conn *model.DatabaseConnection, password string) string {
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%d", conn.Username, password, conn.Host, conn.Port)
	if conn.SSLEnabled {
		uri += "/?tls=true"
	}
	return uri
}

func (d *mongoDriver) Ping(ctx context.Context, dsn string) error {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dsn))
	if err != nil {
		return fmt.Errorf("mongo connect: %w", err)
	}
	defer client.Disconnect(ctx)
	return client.Ping(ctx, nil)
}

func (d *mongoDriver) Tables(ctx context.Context, dsn string) ([]string, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dsn))
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}
	defer client.Disconnect(ctx)

	// database name is embedded in DSN or we can derive it; use default from model
	// We need a separate db name.  We'll parse from DSN later; for now we expect
	// the caller to provide database name.  Actually DSN doesn't embed it for mongo.
	// We handle this in FetchTables.
	return nil, fmt.Errorf("mongo tables requires database name, use FetchTables directly")
}

func (d *mongoDriver) Columns(ctx context.Context, dsn string, table string) ([]ColumnInfo, error) {
	// column info for mongo is inferred from collection documents; not practical via DSN alone
	return nil, fmt.Errorf("mongo columns: use FetchTableColumns (needs db name)")
}

// FetchTableColumns returns columns for a saved connection.
func FetchTableColumns(conn *model.DatabaseConnection, table string, encryptionKey string) ([]ColumnInfo, error) {
	password, err := Decrypt(conn.PasswordEncrypted, encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt password: %w", err)
	}

	var sshPassword, sshKey string
	if conn.UseSSH {
		if conn.SSHPasswordEncrypted != "" {
			sshPassword, err = Decrypt(conn.SSHPasswordEncrypted, encryptionKey)
			if err != nil {
				return nil, fmt.Errorf("decrypt ssh password: %w", err)
			}
		}
		if conn.SSHKeyEncrypted != "" {
			sshKey, err = Decrypt(conn.SSHKeyEncrypted, encryptionKey)
			if err != nil {
				return nil, fmt.Errorf("decrypt ssh key: %w", err)
			}
		}
	}

	return FetchTableColumnsDirect(conn, table, password, sshPassword, sshKey)
}

// FetchTableColumnsDirect returns columns with plaintext creds. Supports SSH tunnel.
func FetchTableColumnsDirect(conn *model.DatabaseConnection, table, plainPassword, sshPassword, sshKey string) ([]ColumnInfo, error) {
	driver := GetDriver(conn.Type)
	if driver == nil {
		return nil, fmt.Errorf("unsupported database type: %s", conn.Type)
	}

	host, port := conn.Host, conn.Port

	if conn.UseSSH {
		tunnel, localAddr, err := NewSSHTunnel(conn.SSHHost, conn.SSHPort, conn.SSHUser, sshPassword, sshKey, host, port)
		if err != nil {
			return nil, fmt.Errorf("ssh tunnel: %w", err)
		}
		defer tunnel.Close()

		h, pStr, err := net.SplitHostPort(localAddr)
		if err != nil {
			return nil, fmt.Errorf("parse tunnel address: %w", err)
		}
		p, err := strconv.Atoi(pStr)
		if err != nil {
			return nil, fmt.Errorf("parse tunnel port: %w", err)
		}
		host, port = h, p
	}

	dsnConn := *conn
	dsnConn.Host = host
	dsnConn.Port = port

	dsn := driver.DSN(&dsnConn, plainPassword)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if conn.Type == "mongodb" {
		// For mongo we need the db name from conn, use listCollections
		return nil, fmt.Errorf("mongo columns not yet supported via DSN")
	}
	return driver.Columns(ctx, dsn, table)
}

// GetDriver returns the driver for the given database type.
func GetDriver(driverType string) Driver {
	switch driverType {
	case "mysql":
		return &mysqlDriver{}
	case "postgresql":
		return &postgresDriver{}
	case "mongodb":
		return &mongoDriver{}
	case "sqlite":
		return &sqliteDriver{}
	default:
		return nil
	}
}

func (d *sqliteDriver) DSN(conn *model.DatabaseConnection, password string) string {
	// SQLite uses file path; password is ignored or used for encryption via PRAGMA key.
	return conn.DatabaseName
}

func (d *sqliteDriver) Ping(ctx context.Context, dsn string) error {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return fmt.Errorf("sqlite open: %w", err)
	}
	defer db.Close()
	return db.PingContext(ctx)
}

func (d *sqliteDriver) Tables(ctx context.Context, dsn string) ([]string, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite open: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx,
		"SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("sqlite tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func (d *sqliteDriver) Columns(ctx context.Context, dsn string, table string) ([]ColumnInfo, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite open: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx,
		"SELECT name, type FROM pragma_table_info(?)", table)
	if err != nil {
		return nil, fmt.Errorf("sqlite columns: %w", err)
	}
	defer rows.Close()

	var cols []ColumnInfo
	for rows.Next() {
		var c ColumnInfo
		if err := rows.Scan(&c.Name, &c.Type); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}
// Also decrypts SSH credentials if UseSSH is true.
func TestConnection(conn *model.DatabaseConnection, encryptionKey string) error {
	password, err := Decrypt(conn.PasswordEncrypted, encryptionKey)
	if err != nil {
		return fmt.Errorf("decrypt password: %w", err)
	}

	var sshPassword, sshKey string
	if conn.UseSSH {
		if conn.SSHPasswordEncrypted != "" {
			sshPassword, err = Decrypt(conn.SSHPasswordEncrypted, encryptionKey)
			if err != nil {
				return fmt.Errorf("decrypt ssh password: %w", err)
			}
		}
		if conn.SSHKeyEncrypted != "" {
			sshKey, err = Decrypt(conn.SSHKeyEncrypted, encryptionKey)
			if err != nil {
				return fmt.Errorf("decrypt ssh key: %w", err)
			}
		}
	}

	return TestConnectionDirect(conn, password, sshPassword, sshKey)
}

// TestConnectionDirect tests a connection with a plaintext password (no decryption).
// Supports SSH tunnel — if conn.UseSSH, establishes tunnel and connects through it.
func TestConnectionDirect(conn *model.DatabaseConnection, plainPassword, sshPassword, sshKey string) error {
	driver := GetDriver(conn.Type)
	if driver == nil {
		return fmt.Errorf("unsupported database type: %s", conn.Type)
	}

	host, port := conn.Host, conn.Port

	// Establish SSH tunnel if enabled
	if conn.UseSSH {
		tunnel, localAddr, err := NewSSHTunnel(conn.SSHHost, conn.SSHPort, conn.SSHUser, sshPassword, sshKey, host, port)
		if err != nil {
			return fmt.Errorf("ssh tunnel: %w", err)
		}
		defer tunnel.Close()

		h, pStr, err := net.SplitHostPort(localAddr)
		if err != nil {
			return fmt.Errorf("parse tunnel address: %w", err)
		}
		p, err := strconv.Atoi(pStr)
		if err != nil {
			return fmt.Errorf("parse tunnel port: %w", err)
		}
		host, port = h, p
	}

	// Copy conn with modified host/port for DSN to point at local tunnel
	dsnConn := *conn
	dsnConn.Host = host
	dsnConn.Port = port

	dsn := driver.DSN(&dsnConn, plainPassword)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return driver.Ping(ctx, dsn)
}

// FetchTables returns the list of tables/collections for a saved connection.
func FetchTables(conn *model.DatabaseConnection, encryptionKey string) ([]string, error) {
	password, err := Decrypt(conn.PasswordEncrypted, encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt password: %w", err)
	}

	var sshPassword, sshKey string
	if conn.UseSSH {
		if conn.SSHPasswordEncrypted != "" {
			sshPassword, err = Decrypt(conn.SSHPasswordEncrypted, encryptionKey)
			if err != nil {
				return nil, fmt.Errorf("decrypt ssh password: %w", err)
			}
		}
		if conn.SSHKeyEncrypted != "" {
			sshKey, err = Decrypt(conn.SSHKeyEncrypted, encryptionKey)
			if err != nil {
				return nil, fmt.Errorf("decrypt ssh key: %w", err)
			}
		}
	}

	return FetchTablesDirect(conn, password, sshPassword, sshKey)
}

// FetchTablesDirect returns tables with plaintext password.
// Supports SSH tunnel — if conn.UseSSH, establishes tunnel before connecting.
func FetchTablesDirect(conn *model.DatabaseConnection, plainPassword, sshPassword, sshKey string) ([]string, error) {
	driver := GetDriver(conn.Type)
	if driver == nil {
		return nil, fmt.Errorf("unsupported database type: %s", conn.Type)
	}

	host, port := conn.Host, conn.Port

	// Establish SSH tunnel if enabled
	if conn.UseSSH {
		tunnel, localAddr, err := NewSSHTunnel(conn.SSHHost, conn.SSHPort, conn.SSHUser, sshPassword, sshKey, host, port)
		if err != nil {
			return nil, fmt.Errorf("ssh tunnel: %w", err)
		}
		defer tunnel.Close()

		h, pStr, err := net.SplitHostPort(localAddr)
		if err != nil {
			return nil, fmt.Errorf("parse tunnel address: %w", err)
		}
		p, err := strconv.Atoi(pStr)
		if err != nil {
			return nil, fmt.Errorf("parse tunnel port: %w", err)
		}
		host, port = h, p
	}

	// Copy conn with modified host/port for DSN to point at local tunnel
	dsnConn := *conn
	dsnConn.Host = host
	dsnConn.Port = port

	dsn := driver.DSN(&dsnConn, plainPassword)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if conn.Type == "mongodb" {
		return fetchMongoTables(ctx, dsn, conn.DatabaseName)
	}
	return driver.Tables(ctx, dsn)
}

func fetchMongoTables(ctx context.Context, dsn, dbName string) ([]string, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dsn))
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}
	defer client.Disconnect(ctx)

	names, err := client.Database(dbName).ListCollectionNames(ctx, bson.D{})
	if err != nil {
		return nil, fmt.Errorf("mongo list collections: %w", err)
	}
	return names, nil
}
