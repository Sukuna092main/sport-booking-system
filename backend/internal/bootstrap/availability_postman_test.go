//go:build postman

package bootstrap

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	payment "github.com/Sukuna092main/sport-booking-system/backend/internal/Payment"
	"github.com/Sukuna092main/sport-booking-system/backend/internal/platform/config"
	"github.com/Sukuna092main/sport-booking-system/backend/internal/platform/testdb"
	"github.com/gin-gonic/gin"
)

// TestPostmanAvailability runs the same collection as Postman Desktop. Only this
// test binary has a clock control. No deployed router or worker is modified.
func TestPostmanAvailability(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Fatal("set TEST_DATABASE_URL to an isolated local PostgreSQL *_test database")
	}
	db := testdb.Open(t)
	testdb.SeedCourts(t, db)
	execBooking(t, db, "INSERT INTO court_pricing(court_id,price_per_slot_vnd) VALUES ($1,50000)", fixtureCourt)

	// Friday 07:30 in Vietnam. The seeded 07:00 slot has already started.
	start := time.Date(2026, 10, 9, 0, 30, 0, 0, time.UTC)
	var minutes atomic.Int64
	now := func() time.Time { return start.Add(time.Duration(minutes.Load()) * time.Minute) }
	cfg := config.Config{
		AppName: "availability-postman", Environment: "test", AppTimezone: "Asia/Ho_Chi_Minh",
		JWTSecret: strings.Repeat("t", 32), JWTTTL: time.Hour, RefreshTokenTTL: 24 * time.Hour,
		PaymentEnabled: true, PaymentProvider: "stripe", PaymentDepositBPS: 3000, PaymentHoldTTL: 35 * time.Minute,
	}
	router := newRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db, now)
	repo := payment.NewRepository(db, nil, now, false)
	for _, minute := range []int64{34, 35} {
		router.POST(fmt.Sprintf("/__test/minute/%d", minute), func(c *gin.Context) {
			minutes.Store(minute)
			count, err := repo.ExpireHolds(c.Request.Context(), 100)
			if err != nil {
				c.Status(500)
				return
			}
			c.JSON(200, gin.H{"expired": count})
		})
	}
	server := httptest.NewServer(router)
	defer server.Close()

	if os.Getenv("SBS_POSTMAN_DESKTOP") == "1" {
		t.Logf("Postman Desktop: set nfrOrigin=%s and run once within 5 minutes", server.URL)
		time.Sleep(5 * time.Minute)
		t.Skip("manual session closed; inspect results in Postman Desktop")
	}

	root := filepath.Join("..", "..", "..")
	out := os.Getenv("SBS_POSTMAN_OUTPUT")
	if out == "" {
		out = filepath.Join(root, "output", "postman")
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	args := []string{"run", filepath.Join(root, "postman", "Sport-Booking-NFR08.postman_collection.json"),
		"--env-var", "nfrOrigin=" + server.URL, "--ignore-redirects", "--timeout-request", "10000",
		"--color", "off", "--reporters", "cli,junit", "--reporter-junit-export", filepath.Join(out, "NFR08.xml")}
	bin := "newman"
	if script := os.Getenv("NEWMAN_JS"); script != "" {
		// A Windows npm install may only provide a .cmd shim.
		bin, args = "node", append([]string{script}, args...)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("Newman: %v", err)
	}
}
