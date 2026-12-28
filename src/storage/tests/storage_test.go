package tests

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/sangtd05/ocrss/src/storage"
)

type dbServer struct {
	createDatabase func(name string) error
	urlForDatabase func(name string) string
}

var (
	serverOnce   sync.Once
	serverErr    error
	pgServer     *dbServer
	mysqlServer  *dbServer
	serverCleans []func()
)

func TestMain(m *testing.M) {
	flag.Parse()
	code := m.Run()
	for _, fn := range serverCleans {
		fn()
	}
	os.Exit(code)
}

func freePort() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port), nil
}

func containerRuntime() (string, error) {
	for _, name := range []string{"docker", "podman"} {
		if _, err := exec.LookPath(name); err == nil {
			return name, nil
		}
	}
	return "", fmt.Errorf("no container runtime found (docker or podman)")
}

func startPostgresServer(image string) (*dbServer, func(), error) {
	dbUser := "testuser"
	dbPass := "password"
	dbName := "ocrsstest"

	testHash := sha256.Sum256([]byte("postgres"))
	containerName := fmt.Sprintf("ocrss-test-pg-%x-%d", testHash[:8], time.Now().UnixNano())
	runtime, err := containerRuntime()
	if err != nil {
		return nil, nil, err
	}
	dbPort, err := freePort()
	if err != nil {
		return nil, nil, err
	}

	cmd := exec.Command(
		runtime, "run", "-d", "--rm",
		"--name", containerName,
		"-p", "127.0.0.1:"+dbPort+":5432",
		"-e", "POSTGRES_USER="+dbUser,
		"-e", "POSTGRES_PASSWORD="+dbPass,
		"-e", "POSTGRES_DB="+dbName,
		image,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start postgres container: %v\n%s", err, string(out))
	}

	adminURL := fmt.Sprintf("postgres://%s:%s@localhost:%s/postgres?sslmode=disable", dbUser, dbPass, dbPort)
	deadline := time.Now().Add(60 * time.Second)
	for {
		db, err := sql.Open("postgres", adminURL)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			pingErr := db.PingContext(ctx)
			cancel()
			db.Close()
			if pingErr == nil {
				break
			}
		}
		if time.Now().After(deadline) {
			stopContainer(runtime, containerName)
			return nil, nil, fmt.Errorf("timed out waiting for postgres container to be ready")
		}
		time.Sleep(200 * time.Millisecond)
	}

	server := &dbServer{
		createDatabase: func(name string) error {
			db, err := sql.Open("postgres", adminURL)
			if err != nil {
				return err
			}
			defer db.Close()
			_, err = db.Exec("create database " + name)
			return err
		},
		urlForDatabase: func(name string) string {
			return fmt.Sprintf("postgres://%s:%s@localhost:%s/%s?sslmode=disable", dbUser, dbPass, dbPort, name)
		},
	}
	return server, func() { stopContainer(runtime, containerName) }, nil
}

func startMysqlServer(image string) (*dbServer, func(), error) {
	dbUser := "testuser"
	dbPass := "password"
	dbName := "ocrsstest"
	dbRootPass := "rootpassword"

	testHash := sha256.Sum256([]byte("mysql"))
	containerName := fmt.Sprintf("ocrss-test-mysql-%x-%d", testHash[:8], time.Now().UnixNano())
	runtime, err := containerRuntime()
	if err != nil {
		return nil, nil, err
	}
	dbPort, err := freePort()
	if err != nil {
		return nil, nil, err
	}

	cmd := exec.Command(
		runtime, "run", "-d", "--rm",
		"--name", containerName,
		"-p", "127.0.0.1:"+dbPort+":3306",
		"-e", "MYSQL_ROOT_PASSWORD="+dbRootPass,
		"-e", "MYSQL_DATABASE="+dbName,
		"-e", "MYSQL_USER="+dbUser,
		"-e", "MYSQL_PASSWORD="+dbPass,
		image,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start mysql container: %v\n%s", err, string(out))
	}

	adminDSN := fmt.Sprintf("root:%s@tcp(127.0.0.1:%s)/?parseTime=true", dbRootPass, dbPort)
	deadline := time.Now().Add(120 * time.Second)
	for {
		db, err := sql.Open("mysql", adminDSN)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			pingErr := db.PingContext(ctx)
			cancel()
			db.Close()
			if pingErr == nil {
				break
			}
		}
		if time.Now().After(deadline) {
			stopContainer(runtime, containerName)
			return nil, nil, fmt.Errorf("timed out waiting for mysql container to be ready")
		}
		time.Sleep(500 * time.Millisecond)
	}

	server := &dbServer{
		createDatabase: func(name string) error {
			db, err := sql.Open("mysql", adminDSN)
			if err != nil {
				return err
			}
			defer db.Close()
			_, err = db.Exec("create database `" + name + "` character set utf8mb4 collate utf8mb4_unicode_ci")
			return err
		},
		urlForDatabase: func(name string) string {
			return fmt.Sprintf("mysql://root:%s@localhost:%s/%s", dbRootPass, dbPort, name)
		},
	}
	return server, func() { stopContainer(runtime, containerName) }, nil
}

func stopContainer(runtime, name string) {
	stop := exec.Command(runtime, "stop", name)
	if err := stop.Run(); err != nil {
		fmt.Printf("failed to stop container %s: %v\n", name, err)
	}
}

func initServers() error {
	serverOnce.Do(func() {
		if pgImage := os.Getenv("OCRSS_POSTGRES_TEST_IMAGE"); pgImage != "" {
			server, cleanup, err := startPostgresServer(pgImage)
			if err != nil {
				serverErr = err
				return
			}
			pgServer = server
			serverCleans = append(serverCleans, cleanup)
		}
		if mysqlImage := os.Getenv("OCRSS_MYSQL_TEST_IMAGE"); mysqlImage != "" {
			server, cleanup, err := startMysqlServer(mysqlImage)
			if err != nil {
				serverErr = err
				return
			}
			mysqlServer = server
			serverCleans = append(serverCleans, cleanup)
		}
	})
	return serverErr
}

func testDatabaseName(t *testing.T) string {
	hash := sha256.Sum256([]byte(t.Name()))
	return fmt.Sprintf("ocrss_%x", hash[:8])
}

func dbtest(t *testing.T, testcase func(t *testing.T, db storage.Storage)) {
	t.Parallel()
	if err := initServers(); err != nil {
		t.Fatalf("failed to start database containers: %v", err)
	}
	if !testing.Short() && (pgServer == nil || mysqlServer == nil) {
		t.Fatalf("OCRSS_POSTGRES_TEST_IMAGE and OCRSS_MYSQL_TEST_IMAGE must be set; use -short to skip docker tests")
	}

	testurls := map[string]string{
		"sqlite": filepath.Join(t.TempDir(), "test.db"),
	}
	if pgServer != nil {
		name := testDatabaseName(t)
		if err := pgServer.createDatabase(name); err != nil {
			t.Fatalf("failed to create postgres database: %v", err)
		}
		testurls["postgres"] = pgServer.urlForDatabase(name)
	}
	if mysqlServer != nil {
		name := testDatabaseName(t)
		if err := mysqlServer.createDatabase(name); err != nil {
			t.Fatalf("failed to create mysql database: %v", err)
		}
		testurls["mysql"] = mysqlServer.urlForDatabase(name)
	}

	for testname, url := range testurls {
		db, err := storage.New(url)
		if err != nil {
			t.Fatalf("failed to init storage for %s: %v", testname, err)
		}
		t.Run(testname, func(t *testing.T) {
			testcase(t, db)
		})
	}
}

func multitest(t *testing.T, testcase func(t *testing.T, url string)) {
	t.Parallel()
	if err := initServers(); err != nil {
		t.Fatalf("failed to start database containers: %v", err)
	}
	if !testing.Short() && (pgServer == nil || mysqlServer == nil) {
		t.Fatalf("OCRSS_POSTGRES_TEST_IMAGE and OCRSS_MYSQL_TEST_IMAGE must be set; use -short to skip docker tests")
	}

	testurls := map[string]string{
		"sqlite": "sqlite://" + filepath.Join(t.TempDir(), "data"),
	}
	if pgServer != nil {
		name := testDatabaseName(t)
		if err := pgServer.createDatabase(name); err != nil {
			t.Fatalf("failed to create postgres database: %v", err)
		}
		testurls["postgres"] = pgServer.urlForDatabase(name)
	}
	if mysqlServer != nil {
		name := testDatabaseName(t)
		if err := mysqlServer.createDatabase(name); err != nil {
			t.Fatalf("failed to create mysql database: %v", err)
		}
		testurls["mysql"] = mysqlServer.urlForDatabase(name)
	}

	for testname, url := range testurls {
		t.Run(testname, func(t *testing.T) {
			testcase(t, url)
		})
	}
}
