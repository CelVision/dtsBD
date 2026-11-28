package store

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	DisplayName  string    `json:"displayName"`
	Role         string    `json:"role"`
	Avatar       string    `json:"avatar"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Match struct {
	ID           int64      `json:"id"`
	RoomID       string     `json:"roomId"`
	Mode         string     `json:"mode"`
	EndingType   string     `json:"endingType"`
	WinnerUserID *int64     `json:"winnerUserId,omitempty"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      *time.Time `json:"endedAt,omitempty"`
	SummaryJSON  string     `json:"summaryJson"`
}

type MatchParticipant struct {
	MatchID     int64 `json:"matchId"`
	UserID      int64 `json:"userId"`
	ClubID      int   `json:"clubId"`
	Kills       int   `json:"kills"`
	DamageDealt int   `json:"damageDealt"`
	SurvivalSec int   `json:"survivalSec"`
	Placement   int   `json:"placement"`
	IsWinner    bool  `json:"isWinner"`
}

// Repository abstracts persistence so SQLite can be swapped for PostgreSQL later.
type Repository interface {
	CountUsers(ctx context.Context) (int, error)
	CreateUser(ctx context.Context, username, passwordHash, displayName string) (*User, error)
	CreateUserWithMeta(ctx context.Context, username, passwordHash, displayName, role, avatar string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByID(ctx context.Context, id int64) (*User, error)
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUserRole(ctx context.Context, id int64, role string) error
	UpdateUserProfile(ctx context.Context, id int64, displayName, avatar string) error
	CreateMatch(ctx context.Context, roomID, mode string) (*Match, error)
	FinishMatch(ctx context.Context, matchID int64, endingType string, winnerUserID *int64, summaryJSON string) error
	ListRecentMatches(ctx context.Context, limit int) ([]Match, error)
	AddMatchParticipant(ctx context.Context, p MatchParticipant) error
	ListMatchParticipants(ctx context.Context, matchID int64) ([]MatchParticipant, error)
	Close() error
}

// SQLiteStore implements Repository on SQLite using WAL mode.
type SQLiteStore struct {
	db *sql.DB
}

func OpenSQLite(ctx context.Context, dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}
	// Single writer connection prevents SQLITE_BUSY under concurrent goroutines.
	db.SetMaxOpenConns(1)

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec %q: %w", pragma, err)
		}
	}

	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	if err := migrateUsersColumns(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate users columns: %w", err)
	}

	return &SQLiteStore{db: db}, nil
}

func migrateUsersColumns(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(users)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	hasRole, hasAvatar := false, false
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return err
		}
		if name == "role" {
			hasRole = true
		} else if name == "avatar" {
			hasAvatar = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !hasRole {
		if _, err := db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'player'`); err != nil {
			return err
		}
	}
	if !hasAvatar {
		if _, err := db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN avatar TEXT NOT NULL DEFAULT 'f_0.gif'`); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLiteStore) DB() *sql.DB {
	return s.db
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) CountUsers(ctx context.Context) (int, error) {
	var cnt int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&cnt); err != nil {
		return 0, err
	}
	return cnt, nil
}

func (s *SQLiteStore) CreateUser(ctx context.Context, username, passwordHash, displayName string) (*User, error) {
	return s.CreateUserWithMeta(ctx, username, passwordHash, displayName, "player", "f_0.gif")
}

func (s *SQLiteStore) CreateUserWithMeta(ctx context.Context, username, passwordHash, displayName, role, avatar string) (*User, error) {
	if role != "admin" {
		role = "player"
	}
	if avatar == "" {
		avatar = "f_0.gif"
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, display_name, role, avatar) VALUES (?, ?, ?, ?, ?)`,
		username, passwordHash, displayName, role, avatar,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &User{
		ID:           id,
		Username:     username,
		PasswordHash: passwordHash,
		DisplayName:  displayName,
		Role:         role,
		Avatar:       avatar,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

func (s *SQLiteStore) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, display_name, role, avatar, created_at FROM users WHERE username = ?`,
		username,
	)
	var u User
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Role, &u.Avatar, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *SQLiteStore) GetUserByID(ctx context.Context, id int64) (*User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, display_name, role, avatar, created_at FROM users WHERE id = ?`,
		id,
	)
	var u User
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Role, &u.Avatar, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *SQLiteStore) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, username, password_hash, display_name, role, avatar, created_at FROM users ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Role, &u.Avatar, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) UpdateUserRole(ctx context.Context, id int64, role string) error {
	if role != "admin" {
		role = "player"
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET role = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		role, id,
	)
	return err
}

func (s *SQLiteStore) UpdateUserProfile(ctx context.Context, id int64, displayName, avatar string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET display_name = ?, avatar = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		displayName, avatar, id,
	)
	return err
}

func (s *SQLiteStore) CreateMatch(ctx context.Context, roomID, mode string) (*Match, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO matches (room_id, mode) VALUES (?, ?)`,
		roomID, mode,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Match{
		ID:          id,
		RoomID:      roomID,
		Mode:        mode,
		StartedAt:   time.Now().UTC(),
		SummaryJSON: "{}",
	}, nil
}

func (s *SQLiteStore) FinishMatch(ctx context.Context, matchID int64, endingType string, winnerUserID *int64, summaryJSON string) error {
	if summaryJSON == "" {
		summaryJSON = "{}"
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE matches SET ending_type = ?, winner_user_id = ?, ended_at = CURRENT_TIMESTAMP, summary_json = ? WHERE id = ?`,
		endingType, winnerUserID, summaryJSON, matchID,
	)
	return err
}

func (s *SQLiteStore) ListRecentMatches(ctx context.Context, limit int) ([]Match, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_id, mode, ending_type, winner_user_id, started_at, ended_at, summary_json
		 FROM matches
		 WHERE ending_type != '' OR ended_at IS NOT NULL
		 ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Match
	for rows.Next() {
		var m Match
		var winner sql.NullInt64
		var ended sql.NullTime
		if err := rows.Scan(&m.ID, &m.RoomID, &m.Mode, &m.EndingType, &winner, &m.StartedAt, &ended, &m.SummaryJSON); err != nil {
			return nil, err
		}
		if winner.Valid {
			v := winner.Int64
			m.WinnerUserID = &v
		}
		if ended.Valid {
			t := ended.Time
			m.EndedAt = &t
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddMatchParticipant(ctx context.Context, p MatchParticipant) error {
	winnerInt := 0
	if p.IsWinner {
		winnerInt = 1
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO match_participants (match_id, user_id, club_id, kills, damage_dealt, survival_sec, placement, is_winner)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.MatchID, p.UserID, p.ClubID, p.Kills, p.DamageDealt, p.SurvivalSec, p.Placement, winnerInt,
	)
	return err
}

func (s *SQLiteStore) ListMatchParticipants(ctx context.Context, matchID int64) ([]MatchParticipant, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT match_id, user_id, club_id, kills, damage_dealt, survival_sec, placement, is_winner
		 FROM match_participants WHERE match_id = ? ORDER BY placement ASC, user_id ASC`,
		matchID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MatchParticipant
	for rows.Next() {
		var p MatchParticipant
		var w int
		if err := rows.Scan(&p.MatchID, &p.UserID, &p.ClubID, &p.Kills, &p.DamageDealt, &p.SurvivalSec, &p.Placement, &w); err != nil {
			return nil, err
		}
		p.IsWinner = w != 0
		out = append(out, p)
	}
	return out, rows.Err()
}
