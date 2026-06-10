// File: j-ticketing/cmd/zitadel_migration/main.go
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// ── DB models ─────────────────────────────────────────────────────────────────

type Admin struct {
	AdminId   uint
	Username  string
	Password  string
	FullName  string
	Email     string
	ZitadelId *string
}

type Customer struct {
	CustId    string
	Email     string
	Password  sql.NullString
	FullName  string
	ZitadelId *string
}

// ── Zitadel API types ─────────────────────────────────────────────────────────

type ZitadelCreateUserRequest struct {
	Human          ZitadelHuman `json:"human"`
	Username       string       `json:"username"`
	OrganizationID string       `json:"organizationId"`
}

type ZitadelHuman struct {
	HashedPassword *ZitadelHashedPassword `json:"hashedPassword,omitempty"`
	Profile        ZitadelProfile         `json:"profile"`
	Email          ZitadelEmail           `json:"email"`
}

type ZitadelHashedPassword struct {
	Hash           string `json:"hash"`
	ChangeRequired bool   `json:"changeRequired"`
}

type ZitadelProfile struct {
	GivenName   string `json:"givenName"`
	FamilyName  string `json:"familyName"`
	DisplayName string `json:"displayName"`
}

type ZitadelEmail struct {
	Email      string `json:"email"`
	IsVerified bool   `json:"isVerified"`
}

type ZitadelCreateUserResponseData struct {
	ID           string `json:"id"`
	CreationDate string `json:"creationDate"`
}

// ── Config ────────────────────────────────────────────────────────────────────

type Config struct {
	DBDSN            string
	ZitadelBaseURL   string
	ZitadelPAT       string
	ZitadelOrgID     string
	MigrateAdmins    bool
	MigrateCustomers bool
	BatchDelayMs     int
}

func loadConfig() Config {
	_ = godotenv.Load()

	return Config{
		DBDSN: fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Kuala_Lumpur",
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "5432"),
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASSWORD", ""),
			getEnv("DB_NAME", "ticketing"),
		),
		ZitadelBaseURL:   strings.TrimRight(getEnv("ZITADEL_BASE_URL", "http://localhost:8080"), "/"),
		ZitadelPAT:       getEnv("ZITADEL_PAT", ""),
		ZitadelOrgID:     getEnv("ZITADEL_MIGRATION_ORG_ID", ""),
		MigrateAdmins:    getEnvBool("MIGRATE_ADMINS", true),
		MigrateCustomers: getEnvBool("MIGRATE_CUSTOMERS", true),
		BatchDelayMs:     getEnvInt("BATCH_DELAY_MS", 100),
	}
}

// ── Summary ───────────────────────────────────────────────────────────────────

type MigrationSummary struct {
	Total    int
	Skipped  int
	Success  int
	Failed   int
	Failures []string
}

func (s *MigrationSummary) print(label string) {
	fmt.Printf("\n── %s Migration Summary ──────────────────────\n", label)
	fmt.Printf("  Total found:      %d\n", s.Total)
	fmt.Printf("  Already migrated: %d\n", s.Skipped)
	fmt.Printf("  Newly migrated:   %d\n", s.Success)
	fmt.Printf("  Failed:           %d\n", s.Failed)
	if len(s.Failures) > 0 {
		fmt.Println("  Failed entries:")
		for _, f := range s.Failures {
			fmt.Printf("    - %s\n", f)
		}
	}
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	cfg := loadConfig()

	if cfg.ZitadelPAT == "" || cfg.ZitadelOrgID == "" {
		log.Fatal("ZITADEL_PAT and ZITADEL_ORG_ID must be set")
	}

	db, err := connectWithRetry(cfg.DBDSN, 10)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	fmt.Println("✓ Connected to database")

	if err := ensureColumns(db); err != nil {
		log.Fatalf("Failed to ensure columns: %v", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}

	if cfg.MigrateAdmins {
		summary := migrateAdmins(db, client, cfg)
		summary.print("Admin")
	}

	if cfg.MigrateCustomers {
		summary := migrateCustomers(db, client, cfg)
		summary.print("Customer")
	}

	fmt.Println("\n✓ Migration complete")
}

// ── Schema ────────────────────────────────────────────────────────────────────

func ensureColumns(db *sql.DB) error {
	stmts := []string{
		`ALTER TABLE "admin" ADD COLUMN IF NOT EXISTS zitadel_id VARCHAR(255) NULL`,
		`ALTER TABLE "customer" ADD COLUMN IF NOT EXISTS zitadel_id VARCHAR(255) NULL`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to add column: %w", err)
		}
	}
	fmt.Println("✓ zitadel_id columns ready")
	return nil
}

// ── Admin migration ───────────────────────────────────────────────────────────

func migrateAdmins(db *sql.DB, client *http.Client, cfg Config) MigrationSummary {
	fmt.Println("\n→ Starting admin migration...")

	rows, err := db.Query(`
		SELECT admin_id, username, password, full_name, email, zitadel_id
		FROM "admin"
		ORDER BY admin_id
	`)
	if err != nil {
		log.Fatalf("Failed to query admins: %v", err)
	}
	defer rows.Close()

	var summary MigrationSummary

	for rows.Next() {
		var a Admin
		if err := rows.Scan(&a.AdminId, &a.Username, &a.Password, &a.FullName, &a.Email, &a.ZitadelId); err != nil {
			log.Printf("Failed to scan admin row: %v", err)
			continue
		}

		summary.Total++

		if a.ZitadelId != nil && *a.ZitadelId != "" {
			summary.Skipped++
			continue
		}

		givenName, familyName := splitName(a.FullName)

		req := ZitadelCreateUserRequest{
			Username:       a.Username,
			OrganizationID: cfg.ZitadelOrgID,
			Human: ZitadelHuman{
				Profile: ZitadelProfile{
					GivenName:   givenName,
					FamilyName:  familyName,
					DisplayName: a.Username,
				},
				Email: ZitadelEmail{
					Email:      a.Email,
					IsVerified: true,
				},
			},
		}

		if a.Password != "" {
			req.Human.HashedPassword = &ZitadelHashedPassword{
				Hash:           a.Password,
				ChangeRequired: false,
			}
		}

		zitadelID, err := createZitadelUser(client, cfg, req)
		if err != nil {
			msg := fmt.Sprintf("admin_id=%d email=%s: %v", a.AdminId, a.Email, err)
			log.Printf("✗ Failed: %s", msg)
			summary.Failed++
			summary.Failures = append(summary.Failures, msg)
		} else {
			if err := setZitadelID(db, "admin", "admin_id", strconv.FormatUint(uint64(a.AdminId), 10), zitadelID); err != nil {
				log.Printf("✗ Saved to Zitadel but failed to write zitadel_id for admin_id=%d: %v", a.AdminId, err)
			} else {
				summary.Success++
				fmt.Printf("  ✓ Admin %d (%s) → %s\n", a.AdminId, a.Email, zitadelID)
			}
		}

		time.Sleep(time.Duration(cfg.BatchDelayMs) * time.Millisecond)
	}

	return summary
}

// ── Customer migration ────────────────────────────────────────────────────────

func migrateCustomers(db *sql.DB, client *http.Client, cfg Config) MigrationSummary {
	fmt.Println("\n→ Starting customer migration...")

	rows, err := db.Query(`
		SELECT cust_id, email, password, full_name, zitadel_id
		FROM "customer"
		ORDER BY cust_id
	`)
	if err != nil {
		log.Fatalf("Failed to query customers: %v", err)
	}
	defer rows.Close()

	var summary MigrationSummary

	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.CustId, &c.Email, &c.Password, &c.FullName, &c.ZitadelId); err != nil {
			log.Printf("Failed to scan customer row: %v", err)
			continue
		}

		summary.Total++

		if c.ZitadelId != nil && *c.ZitadelId != "" {
			summary.Skipped++
			continue
		}

		givenName, familyName := splitName(c.FullName)

		req := ZitadelCreateUserRequest{
			Username:       c.Email,
			OrganizationID: cfg.ZitadelOrgID,
			Human: ZitadelHuman{
				Profile: ZitadelProfile{
					GivenName:   givenName,
					FamilyName:  familyName,
					DisplayName: c.Email,
				},
				Email: ZitadelEmail{
					Email:      c.Email,
					IsVerified: true,
				},
			},
		}

		if c.Password.Valid && c.Password.String != "" {
			req.Human.HashedPassword = &ZitadelHashedPassword{
				Hash:           c.Password.String,
				ChangeRequired: false,
			}
		} else {
			summary.Skipped++
			continue
		}

		zitadelID, err := createZitadelUser(client, cfg, req)
		if err != nil {
			msg := fmt.Sprintf("cust_id=%s email=%s: %v", c.CustId, c.Email, err)
			log.Printf("✗ Failed: %s", msg)
			summary.Failed++
			summary.Failures = append(summary.Failures, msg)
		} else {
			if err := setZitadelID(db, "customer", "cust_id", c.CustId, zitadelID); err != nil {
				log.Printf("✗ Saved to Zitadel but failed to write zitadel_id for cust_id=%s: %v", c.CustId, err)
			} else {
				summary.Success++
				fmt.Printf("  ✓ Customer %s (%s) → %s\n", c.CustId, c.Email, zitadelID)
			}
		}

		time.Sleep(time.Duration(cfg.BatchDelayMs) * time.Millisecond)
	}

	return summary
}

// ── Zitadel API ───────────────────────────────────────────────────────────────

func createZitadelUser(client *http.Client, cfg Config, req ZitadelCreateUserRequest) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal error: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, cfg.ZitadelBaseURL+"/v2/users/new", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("request build error: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+cfg.ZitadelPAT)

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("http error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("zitadel returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result ZitadelCreateUserResponseData
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("unmarshal error: %w", err)
	}

	if result.ID == "" {
		return "", fmt.Errorf("empty ID in response: %s", string(respBody))
	}

	return result.ID, nil
}

// ── DB helpers ────────────────────────────────────────────────────────────────

func setZitadelID(db *sql.DB, table, idCol, recordID, zitadelID string) error {
	query := fmt.Sprintf(`UPDATE "%s" SET zitadel_id = $1 WHERE "%s" = $2`, table, idCol)

	var err error
	for i := 1; i <= 5; i++ {
		_, err = db.Exec(query, zitadelID, recordID)
		if err == nil {
			return nil
		}
		log.Printf("DB write attempt %d/5 failed: %v — retrying in 2s...", i, err)
		time.Sleep(2 * time.Second)
	}
	return err
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func splitName(fullName string) (givenName, familyName string) {
	parts := strings.Fields(strings.TrimSpace(fullName))
	switch len(parts) {
	case 0:
		return "Unknown", "Unknown"
	case 1:
		return parts[0], "Unknown"
	default:
		return parts[0], strings.Join(parts[1:], " ")
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v == "true" || v == "1"
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// ── DB connection helpers ─────────────────────────────────────────────────────

func connectWithRetry(dsn string, maxRetries int) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	for i := 1; i <= maxRetries; i++ {
		if err = db.Ping(); err == nil {
			return db, nil
		}
		log.Printf("DB not ready (attempt %d/%d): %v — retrying in 3s...", i, maxRetries, err)
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("could not connect after %d attempts: %w", maxRetries, err)
}
