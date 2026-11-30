package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"sdc/domain"
)

// PublishCandidate is a guild eligible for the VK/Telegram feed:
// the bot is in the server and it has more than 100 members.
type PublishCandidate struct {
	ID          string
	Name        string
	Description string
	LegacyTags  string
}

func (s *Store) PublishCandidates(ctx context.Context) ([]PublishCandidate, error) {
	q := fmt.Sprintf(
		`SELECT id, name, description, legacy_tags
		 FROM guilds
		 WHERE members > %d AND is_bot = 1`,
		domain.PublishMinMembers,
	)
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []PublishCandidate
	for rows.Next() {
		var (
			c    PublishCandidate
			name sql.NullString
			desc sql.NullString
			tags sql.NullString
		)
		if err := rows.Scan(&c.ID, &name, &desc, &tags); err != nil {
			return nil, err
		}
		c.Name = name.String
		c.Description = desc.String
		c.LegacyTags = tags.String
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) PublishCandidate(ctx context.Context, id string) (*PublishCandidate, error) {
	items, err := s.PublishCandidatesByIDs(ctx, []string{id})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	item := items[0]
	return &item, nil
}

// PublishCandidatesByIDs loads post text for specific guilds. Member count is
// not rechecked: the caller already saw it on the Discord event.
func (s *Store) PublishCandidatesByIDs(ctx context.Context, ids []string) ([]PublishCandidate, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var out []PublishCandidate
	for _, batch := range chunkStrings(ids, syncIDBatchSize) {
		args := make([]any, len(batch))
		ph := make([]string, len(batch))
		for i, id := range batch {
			args[i] = id
			ph[i] = "?"
		}
		q := `SELECT id, name, description, legacy_tags FROM guilds WHERE id IN (` + strings.Join(ph, ",") + `)`
		rows, err := s.db.QueryContext(ctx, q, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var (
				c    PublishCandidate
				name sql.NullString
				desc sql.NullString
				tags sql.NullString
			)
			if err := rows.Scan(&c.ID, &name, &desc, &tags); err != nil {
				_ = rows.Close()
				return nil, err
			}
			c.Name = name.String
			c.Description = desc.String
			c.LegacyTags = tags.String
			out = append(out, c)
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
