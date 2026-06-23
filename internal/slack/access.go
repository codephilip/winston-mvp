package slack

import (
	"log"
	"os"
	"strings"
	"sync"
)

// Access control for the Socket Mode entrypoint.
//
// Socket Mode is the only way into this machine: there is no inbound port and
// no public URL. But anyone who shares a channel or DM with the bot could still
// try to make it run commands on your host. The allowlist below is the guard
// that decides WHICH Slack users are permitted to drive the bot.
//
// Configure it with SLACK_ALLOWED_USERS (comma-separated Slack user IDs, e.g.
// "U0123ABCD,U0456EFGH"). If that is empty, SLACK_OWNER_ID is used as a
// single-user allowlist. If BOTH are empty the bot is OPEN to every user it can
// see — it logs a loud warning on startup and on every message. Never run an
// open bot on a machine you care about.

// deniedMessage is shown to users who are not on the allowlist.
const deniedMessage = ":no_entry: You're not authorized to use this bot. Ask the owner to add your Slack user ID to SLACK_ALLOWED_USERS."

var (
	allowedUsers     map[string]bool
	allowedUsersOnce sync.Once
	allowOpen        bool
)

func loadAllowedUsers() {
	allowedUsersOnce.Do(func() {
		allowedUsers = map[string]bool{}
		raw := os.Getenv("SLACK_ALLOWED_USERS")
		if raw == "" {
			raw = os.Getenv("SLACK_OWNER_ID")
		}
		for _, id := range strings.Split(raw, ",") {
			id = strings.TrimSpace(id)
			if id != "" {
				allowedUsers[id] = true
			}
		}
		if len(allowedUsers) == 0 {
			allowOpen = true
			log.Printf("[slack/access] WARNING: no SLACK_ALLOWED_USERS or SLACK_OWNER_ID set — " +
				"ANY Slack user who can reach this bot can run commands on this machine. " +
				"Set SLACK_ALLOWED_USERS to lock it down.")
		} else {
			log.Printf("[slack/access] allowlist active: %d user(s) permitted", len(allowedUsers))
		}
	})
}

// userAllowed reports whether the given Slack user ID may drive the bot.
// An empty userID is always denied. With no allowlist configured the bot is
// open (allowOpen) — this is intentional for zero-config local demos but is
// logged loudly so it is never a silent default in production.
func userAllowed(userID string) bool {
	loadAllowedUsers()
	if allowOpen {
		return true
	}
	if userID == "" {
		return false
	}
	return allowedUsers[userID]
}
