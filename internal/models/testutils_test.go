package models

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

// GetCurrentFileDir returns the absolute path to the directory containing
// the Go source file where this function is called.
func getCurrentFileDir() (string, error) {
	// The 0 parameter means "current function".
	_, file, _, ok := runtime.Caller(1) // Use 1 to get the caller's file
	if !ok {
		return "", errors.New("cannot get the caller's file path")
	}
	// Return terrorshe directory of the file
	return filepath.Dir(file), nil
}

func newTestDB(t *testing.T) *sql.DB {
	// TODO: move .env loading to a common place if needed elsewhere
	err := godotenv.Load("../../.env")
	if err != nil {
		t.Fatal("Error loading .env file")
	}

	testUser := os.Getenv("TEST_MYSQL_USER")
	testPassword := os.Getenv("TEST_MYSQL_PASSWORD")
	testDBName := os.Getenv("TEST_MYSQL_DATABASE")
	testPort := os.Getenv("TEST_MYSQL_PORT")

	// Start the test database container in detached mode
	// docker compose -f docker-compose.test.yml up -d
	upCmd := exec.Command("docker", "compose", "-f", "docker-compose.test.yml", "up", "-d")
	fileDir, err := getCurrentFileDir()
	if err != nil {
		t.Fatal(err)
	}
	upCmd.Dir = fileDir + "/../.."
	if out, err := upCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to start test db: %v\n%s", err, string(out))
	}

	t.Logf("Started test database container")

	// Resolve the container ID for the service 'test-db'
	psCmd := exec.Command("docker", "compose", "-f", "docker-compose.test.yml", "ps", "-q", "test-db")
	psCmd.Dir = upCmd.Dir
	cidBytes, err := psCmd.Output()
	if err != nil {
		t.Fatalf("failed to get container id: %v", err)
	}
	containerID := string(bytes.TrimSpace(cidBytes))
	if containerID == "" {
		t.Fatal("no container id found for service 'test-db'")
	}

	// Poll the container health status until it reports 'healthy' or timeout
	deadline := time.Now().Add(60 * time.Second)
	for {
		inspectCmd := exec.Command("docker", "inspect", "-f", "{{.State.Health.Status}}", containerID)
		inspectCmd.Dir = upCmd.Dir
		statusBytes, err := inspectCmd.Output()
		status := string(bytes.TrimSpace(statusBytes))
		if err == nil && status == "healthy" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("container did not become healthy in time; last status: %q, err: %v", status, err)
		}
		time.Sleep(1 * time.Second)
	}

	t.Logf("Test database is healthy")

	// Run the migrations to create the required tables
	migrateCmd := exec.Command(
		"atlas", "migrate", "apply",
		"--env", "local",
		"--url", "mysql://"+testUser+":"+testPassword+"@127.0.0.1:"+testPort+"/"+testDBName,
	)
	migrateCmd.Dir = upCmd.Dir + "/db"
	if out, err := migrateCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to run core migrations: %v\n%s", err, string(out))
	}

	migrateCmd = exec.Command("atlas", "migrate", "apply", "--env", "test", "--exec-order", "non-linear")
	migrateCmd.Dir = upCmd.Dir + "/db"
	if out, err := migrateCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to run test migrations: %v\n%s", err, string(out))
	}

	t.Logf("Applied database migrations")

	// Build DSN including host and port
	dsn := testUser + ":" + testPassword + "@tcp(127.0.0.1:" + testPort + ")/" + testDBName + "?parseTime=true&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		defer db.Close()

		// Stop and remove the test database container for this compose project
		downCmd := exec.Command("docker", "compose", "-f", "docker-compose.test.yml", "down", "--volumes", "--rmi", "all")
		downCmd.Dir = upCmd.Dir
		_ = downCmd.Run()
		t.Logf("Stopped and removed test database container")
	})

	return db
}
