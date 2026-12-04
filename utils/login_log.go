package utils

import (
	"database/sql"
	"log"
)

type loginEvent struct {
	userID string
	ip     string
	ua     string
	status string // success | failed | logout
}

var (
	loginCh       chan loginEvent
	loginDB       *sql.DB
	loginStarted  bool
	loginChanSize = 1024
)

// InitLoginLogger ...
func InitLoginLogger(dbx *sql.DB) {
	if loginStarted {
		return
	}
	loginDB = dbx
	loginCh = make(chan loginEvent, loginChanSize)
	loginStarted = true

	go func() {
		for ev := range loginCh {
			if loginDB == nil {
				continue
			}
			_, err := loginDB.Exec(`
				INSERT INTO sc_auth.login_history (id, user_id, ip, user_agent, status, created_at)
				VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW())
			`, ev.userID, ev.ip, ev.ua, ev.status)
			if err != nil {
				log.Printf("[loginlog] insert error: %v", err)
			}
		}
	}()
}

// LogLoginAsync ...
func LogLoginAsync(userID, ip, ua, status string) {
	if !loginStarted || loginCh == nil {
		return
	}
	select {
	case loginCh <- loginEvent{userID: userID, ip: ip, ua: ua, status: status}:
	default:
	}
}
