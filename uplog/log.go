package uplog

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const DefaultPath = "uplog.sqlite"

type Event struct {
	ID         int64
	GuildID    string
	GuildName  string
	UserID     string
	Username   string
	ChannelID  string
	UpAtMs     int64
	PrevUpAtMs int64
	DelayMs    *int64
	Boost      int
	HadCaptcha bool
	Delta      int64
	CreatedAt  int64
}

func (e Event) UpAt() time.Time {
	return time.UnixMilli(e.UpAtMs)
}

type Log struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
}

func Open(path string) (*Log, error) {
	if path == "" {
		path = DefaultPath
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma wal: %w", err)
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma busy_timeout: %w", err)
	}
	if _, err := db.Exec(`PRAGMA synchronous=NORMAL`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma synchronous: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Log{db: db, path: path}, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS ups (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  guild_id TEXT NOT NULL,
  guild_name TEXT NOT NULL DEFAULT '',
  user_id TEXT NOT NULL,
  username TEXT NOT NULL DEFAULT '',
  channel_id TEXT NOT NULL DEFAULT '',
  up_at_ms INTEGER NOT NULL,
  prev_up_at_ms INTEGER NOT NULL DEFAULT 0,
  delay_ms INTEGER,
  boost INTEGER NOT NULL DEFAULT 0,
  had_captcha INTEGER NOT NULL DEFAULT 0,
  delta INTEGER NOT NULL DEFAULT 0,
  created_at_ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ups_guild_upat ON ups(guild_id, up_at_ms);
CREATE INDEX IF NOT EXISTS idx_ups_upat ON ups(up_at_ms);
`

func (l *Log) Close() error {
	if l == nil || l.db == nil {
		return nil
	}
	return l.db.Close()
}

func (l *Log) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

func (l *Log) Insert(ctx context.Context, e Event) error {
	if l == nil || l.db == nil {
		return nil
	}
	if e.CreatedAt == 0 {
		e.CreatedAt = time.Now().UnixMilli()
	}
	captcha := 0
	if e.HadCaptcha {
		captcha = 1
	}
	var delay any
	if e.DelayMs != nil {
		delay = *e.DelayMs
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	_, err := l.db.ExecContext(ctx, `
		INSERT INTO ups (
			guild_id, guild_name, user_id, username, channel_id,
			up_at_ms, prev_up_at_ms, delay_ms, boost, had_captcha, delta, created_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.GuildID, e.GuildName, e.UserID, e.Username, e.ChannelID,
		e.UpAtMs, e.PrevUpAtMs, delay, e.Boost, captcha, e.Delta, e.CreatedAt,
	)
	return err
}

func (l *Log) All(ctx context.Context) ([]Event, error) {
	if l == nil || l.db == nil {
		return nil, nil
	}
	rows, err := l.db.QueryContext(ctx, `
		SELECT id, guild_id, guild_name, user_id, username, channel_id,
		       up_at_ms, prev_up_at_ms, delay_ms, boost, had_captcha, delta, created_at_ms
		FROM ups ORDER BY up_at_ms ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvents(rows)
}

func (l *Log) ByGuild(ctx context.Context, guildID string) ([]Event, error) {
	if l == nil || l.db == nil {
		return nil, nil
	}
	rows, err := l.db.QueryContext(ctx, `
		SELECT id, guild_id, guild_name, user_id, username, channel_id,
		       up_at_ms, prev_up_at_ms, delay_ms, boost, had_captcha, delta, created_at_ms
		FROM ups WHERE guild_id = ? ORDER BY up_at_ms ASC, id ASC`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvents(rows)
}

func scanEvents(rows *sql.Rows) ([]Event, error) {
	var out []Event
	for rows.Next() {
		var e Event
		var delay sql.NullInt64
		var captcha int
		if err := rows.Scan(
			&e.ID, &e.GuildID, &e.GuildName, &e.UserID, &e.Username, &e.ChannelID,
			&e.UpAtMs, &e.PrevUpAtMs, &delay, &e.Boost, &captcha, &e.Delta, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		if delay.Valid {
			v := delay.Int64
			e.DelayMs = &v
		}
		e.HadCaptcha = captcha != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

func DelayMs(bumpAt, prevUpAt time.Time, cooldown time.Duration) *int64 {
	return DelayMsSince(bumpAt, prevUpAt, cooldown, time.Time{})
}

// DelayMsSince is delay after cooldown, or nil if there is no previous bump
// in the current season (season reset sentinel, first up after reset).
func DelayMsSince(bumpAt, prevUpAt time.Time, cooldown time.Duration, seasonStart time.Time) *int64 {
	if prevUpAt.IsZero() {
		return nil
	}
	if !seasonStart.IsZero() && !prevUpAt.After(seasonStart) {
		return nil
	}
	v := bumpAt.Sub(prevUpAt.Add(cooldown)).Milliseconds()
	return &v
}
