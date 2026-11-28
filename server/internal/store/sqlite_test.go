package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"dts2d/internal/store"
)

func TestSQLiteWALAndCRUD(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")

	repo, err := store.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	var journalMode string
	if err := repo.DB().QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("expected WAL journal_mode, got %q", journalMode)
	}

	u, err := repo.CreateUser(ctx, "sakuya", "hash123", "十六夜咲夜")
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	cnt, err := repo.CountUsers(ctx)
	if err != nil || cnt != 1 {
		t.Fatalf("CountUsers expected 1, got %d (err=%v)", cnt, err)
	}
	fetched, err := repo.GetUserByUsername(ctx, "sakuya")
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}
	if fetched.ID != u.ID || fetched.DisplayName != "十六夜咲夜" || fetched.Role != "player" || fetched.Avatar != "f_0.gif" {
		t.Fatalf("unexpected user fetched: %+v", fetched)
	}
	adminU, err := repo.CreateUserWithMeta(ctx, "root", "hash456", "红暮", "admin", "f_5.gif")
	if err != nil {
		t.Fatalf("CreateUserWithMeta failed: %v", err)
	}
	byID, err := repo.GetUserByID(ctx, adminU.ID)
	if err != nil || byID.Role != "admin" || byID.Avatar != "f_5.gif" {
		t.Fatalf("GetUserByID failed: %+v (err=%v)", byID, err)
	}
	if err := repo.UpdateUserRole(ctx, u.ID, "admin"); err != nil {
		t.Fatalf("UpdateUserRole failed: %v", err)
	}
	if err := repo.UpdateUserProfile(ctx, u.ID, "咲夜改", "f_3.gif"); err != nil {
		t.Fatalf("UpdateUserProfile failed: %v", err)
	}
	users, err := repo.ListUsers(ctx)
	if err != nil || len(users) != 2 {
		t.Fatalf("ListUsers expected 2, got %d (err=%v)", len(users), err)
	}

	m, err := repo.CreateMatch(ctx, "room-1", "quick")
	if err != nil {
		t.Fatalf("CreateMatch failed: %v", err)
	}
	if err := repo.AddMatchParticipant(ctx, store.MatchParticipant{
		MatchID:     m.ID,
		UserID:      u.ID,
		ClubID:      2,
		Kills:       4,
		DamageDealt: 1850,
		SurvivalSec: 420,
		Placement:   1,
		IsWinner:    true,
	}); err != nil {
		t.Fatalf("AddMatchParticipant failed: %v", err)
	}
	if err := repo.FinishMatch(ctx, m.ID, "last_survivor", &u.ID, `{"kills":4}`); err != nil {
		t.Fatalf("FinishMatch failed: %v", err)
	}
	recent, err := repo.ListRecentMatches(ctx, 10)
	if err != nil || len(recent) != 1 || recent[0].EndingType != "last_survivor" || recent[0].EndedAt == nil {
		t.Fatalf("ListRecentMatches unexpected: %+v (err=%v)", recent, err)
	}

	parts, err := repo.ListMatchParticipants(ctx, m.ID)
	if err != nil {
		t.Fatalf("ListMatchParticipants failed: %v", err)
	}
	if len(parts) != 1 || !parts[0].IsWinner || parts[0].ClubID != 2 {
		t.Fatalf("unexpected participants: %+v", parts)
	}
}
