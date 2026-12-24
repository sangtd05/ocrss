package mysql

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
)

type MySQLStorage struct {
	db *sql.DB
}

func parseDataSource(connStr string) (string, error) {
	u, err := url.Parse(connStr)
	if err != nil {
		return "", fmt.Errorf("parse mysql url: %w", err)
	}
	if u.Scheme != "mysql" && u.Scheme != "mariadb" {
		return "", fmt.Errorf("unsupported mysql scheme %q", u.Scheme)
	}

	host := u.Host
	if host == "" {
		host = "localhost:3306"
	} else if _, _, err := net.SplitHostPort(host); err != nil {
		h := strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
		host = net.JoinHostPort(h, "3306")
	}

	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return "", fmt.Errorf("mysql database name missing")
	}

	query := u.Query()
	cfg, err := mysqldriver.ParseDSN(fmt.Sprintf("u:p@tcp(%s)/%s?%s", host, dbName, query.Encode()))
	if err != nil {
		return "", fmt.Errorf("parse mysql options: %w", err)
	}

	cfg.User = ""
	cfg.Passwd = ""
	if u.User != nil {
		cfg.User = u.User.Username()
		if passwd, ok := u.User.Password(); ok {
			cfg.Passwd = passwd
		}
	}
	cfg.Net = "tcp"
	cfg.Addr = host
	cfg.DBName = dbName
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = false

	return cfg.FormatDSN(), nil
}

func New(connStr string) (*MySQLStorage, error) {
	dsn, err := parseDataSource(connStr)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	log.Print("connected to mysql")
	return &MySQLStorage{db: db}, nil
}

func (s *MySQLStorage) Close() error {
	return s.db.Close()
}
