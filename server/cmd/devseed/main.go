package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"synchub/server/internal/identity"
)

func main() {
	if os.Getenv("SYNCHUB_DEV_SEED") != "1" {
		log.Fatal("set SYNCHUB_DEV_SEED=1 to create development users")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	tx, err := db.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)
	workspaceID, err := identity.ID()
	if err != nil {
		log.Fatal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO workspaces (id,name,display_name) VALUES ($1,'main','Main') ON CONFLICT (name) DO NOTHING`, workspaceID)
	if err != nil {
		log.Fatal(err)
	}
	err = tx.QueryRow(ctx, `SELECT id FROM workspaces WHERE name='main'`).Scan(&workspaceID)
	if err != nil {
		log.Fatal(err)
	}
	for _, account := range []struct{ username, email, role, env string }{
		{"admin", "admin@localhost", "admin", "SYNCHUB_ADMIN_PASSWORD"},
		{"alice", "alice@localhost", "member", "SYNCHUB_ALICE_PASSWORD"},
		{"bob", "bob@localhost", "member", "SYNCHUB_BOB_PASSWORD"},
	} {
		password := os.Getenv(account.env)
		if len(password) < 12 {
			log.Fatalf("%s must contain at least 12 characters", account.env)
		}
		id, err := identity.ID()
		if err != nil {
			log.Fatal(err)
		}
		hash, err := identity.HashPassword(password)
		if err != nil {
			log.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO users (id,username,email,password_hash,display_name) VALUES ($1,$2,$3,$4,$2) ON CONFLICT DO NOTHING`, id, account.username, account.email, hash)
		if err != nil {
			log.Fatal(err)
		}
		err = tx.QueryRow(ctx, `SELECT id FROM users WHERE username=$1 AND deleted_at IS NULL`, account.username).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			log.Fatalf("user %s is deleted or conflicts with existing data", account.username)
		}
		if err != nil {
			log.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3) ON CONFLICT (workspace_id,user_id) DO NOTHING`, workspaceID, id, account.role)
		if err != nil {
			log.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Development accounts ready: admin, alice, bob. Existing passwords were preserved.")
}
