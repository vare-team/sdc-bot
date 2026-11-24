package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	FavoriteStatusBit = 0x8
	UpCooldown        = 4 * time.Hour
	CaptchaTTL        = 15 * time.Second
	PublishMinMembers = 100                  // VK/Telegram feed: members must be greater than this
	StaffGuildID      = "669867414409969664" // shards + remove
	ShardsGuildID     = "669961614434500620" // shards only
	OpsGuildID        = "616205640938946560" // ops; no guilds row required
)

// InternalGuildIDs may host the bot without a monitoring row in guilds.
// GuildCreate must not leave them; cron must not flag them as missing.
var InternalGuildIDs = map[string]struct{}{
	StaffGuildID: {},
	OpsGuildID:   {},
}

func IsInternalGuild(id string) bool {
	_, ok := InternalGuildIDs[id]
	return ok
}

// PublishEligible is the member threshold for the VK/Telegram feed.
func PublishEligible(members int) bool {
	return members > PublishMinMembers
}

// PublishOnGrowth reports that a guild just crossed PublishMinMembers.
// A missing previous count counts as a cross when the guild is already large.
func PublishOnGrowth(members, prev int, hasPrev bool) bool {
	if !PublishEligible(members) {
		return false
	}
	if !hasPrev {
		return true
	}
	return !PublishEligible(prev)
}

type Guild struct {
	ID         string
	Name       string
	Icon       string
	UpAt       time.Time
	Status     int64
	Boost      int
	BoostEndAt *time.Time
	UpCount    int64
	Members    int
	UserID     string
	IsBot      bool
	Socials    map[string]string
	DeletedAt  *time.Time
}

func (g Guild) HasBoost() bool {
	return g.Boost > 0
}

func (g Guild) IsFavorite() bool {
	return g.Status&FavoriteStatusBit != 0
}

func (g Guild) OnCooldown(now time.Time) bool {
	if g.UpAt.IsZero() {
		return false
	}
	return now.Sub(g.UpAt) <= UpCooldown
}

func (g Guild) CooldownEndsAt() time.Time {
	return g.UpAt.Add(UpCooldown)
}

// DiscordTime formats t as a Discord long-time timestamp plus leftover ms.
// Discord has no millisecond precision; the suffix is timezone-independent.
func DiscordTime(t time.Time) string {
	unix := t.Unix()
	ms := t.UnixMilli() % 1000
	if ms < 0 {
		ms += 1000
	}
	if ms == 0 {
		return fmt.Sprintf("<t:%d:T>", unix)
	}
	return fmt.Sprintf("<t:%d:T>.%03d", unix, ms)
}

// FormatUpCooldown is the red-embed text when /up is still on cooldown.
// Discord :R rounds to whole seconds and says "now" in the last 999ms, so
// that window uses an explicit remaining-ms duration instead.
func FormatUpCooldown(ends, now time.Time) string {
	left := ends.Sub(now)
	stamp := DiscordTime(ends)
	if left > 0 && left < time.Second {
		return fmt.Sprintf("Up ещё %dмс: %s", left.Milliseconds(), stamp)
	}
	return fmt.Sprintf("Up <t:%d:R>: %s", ends.Unix(), stamp)
}

func ParseSocials(raw []byte) map[string]string {
	if len(raw) == 0 {
		return nil
	}
	var socials map[string]string
	if err := json.Unmarshal(raw, &socials); err != nil {
		return nil
	}
	return socials
}
