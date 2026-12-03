package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/gorm"
	"mindora/backend/internal/config"
	"mindora/backend/internal/database"
)

type targetUser struct {
	ID    string
	Name  string
	Email string
	Role  string
}

// IsConfirmedTestAccount returns true strictly for conclusively disposable dev/test accounts.
// Admin accounts and ordinary personal emails are always preserved.
func IsConfirmedTestAccount(role, email string) bool {
	if strings.ToLower(strings.TrimSpace(role)) == "admin" {
		return false
	}

	e := strings.ToLower(strings.TrimSpace(email))
	if e == "" {
		return false
	}

	if strings.HasSuffix(e, "@mindora.test") {
		return true
	}

	if !strings.HasSuffix(e, "@mindora.app") {
		return false
	}

	exactMatches := map[string]bool{
		"test.student.ui@mindora.app":  true,
		"teststudent@mindora.app":      true,
		"teststudent2026@mindora.app":  true,
		"range.test@mindora.app":       true,
		"range2@mindora.app":           true,
		"concurrency.test@mindora.app": true,
	}
	if exactMatches[e] {
		return true
	}

	prefixes := []string{
		"rec_test_",
		"smoke_test_",
		"aitest_",
		"groq.",
		"flow.test.",
		"prod.test.",
		"phase3.test.",
		"study.test.",
		"turnstile.test.",
		"http.test.",
		"portal.",
		"admintst.",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(e, p) {
			return true
		}
	}

	return false
}

func main() {
	confirm := flag.Bool("confirm", false, "Execute deletion of matched disposable test accounts (default: dry-run)")
	flag.Parse()

	cfg := config.LoadConfig()
	if strings.EqualFold(cfg.Env, "production") || strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("Refusing to run test account cleanup in production environment")
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	var all []targetUser
	if err := db.DB.Raw(`
		SELECT u.id::text AS id, u.name, u.email, r.name AS role
		FROM users u
		JOIN roles r ON r.id = u.role_id
		ORDER BY u.created_at ASC
	`).Scan(&all).Error; err != nil {
		log.Fatalf("Failed to query users: %v", err)
	}

	var matched []targetUser
	for _, u := range all {
		if IsConfirmedTestAccount(u.Role, u.Email) {
			matched = append(matched, u)
		}
	}

	fmt.Printf("Total users scanned: %d | Confirmed disposable test accounts: %d | Preserved: %d\n",
		len(all), len(matched), len(all)-len(matched))

	if len(matched) == 0 {
		fmt.Println("No disposable test accounts found.")
		return
	}

	if !*confirm {
		fmt.Println("Dry-run mode (pass -confirm to delete matched accounts):")
		for i, u := range matched {
			if i < 15 {
				fmt.Printf("  [DRY-RUN] %s (%s)\n", u.Email, u.Name)
			}
		}
		if len(matched) > 15 {
			fmt.Printf("  ... and %d more matched test accounts.\n", len(matched)-15)
		}
		return
	}

	ids := make([]string, 0, len(matched))
	for _, u := range matched {
		ids = append(ids, u.ID)
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// Delete RESTRICT foreign-key dependents first; product tables cascade on delete
		if err := tx.Exec("DELETE FROM auth_sessions WHERE user_id IN ?", ids).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM auth_identities WHERE user_id IN ?", ids).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM users WHERE id IN ?", ids).Error
	})
	if err != nil {
		log.Fatalf("Cleanup transaction failed: %v", err)
	}

	fmt.Printf("Successfully removed %d confirmed test accounts and their dependent records.\n", len(ids))
}
