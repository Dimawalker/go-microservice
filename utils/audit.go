package utils

import (
    "log/slog"
    "time"
)

type AuditEntry struct {
    Action string
    UserID int
    At     time.Time
}

type AuditLog struct {
    ch chan AuditEntry
}

func NewAuditLog(workers, bufSize int) *AuditLog {
    a := &AuditLog{ch: make(chan AuditEntry, bufSize)}
    for i := 0; i < workers; i++ {
        go a.worker()
    }
    return a
}

func (a *AuditLog) worker() {
    for e := range a.ch {
        slog.Info("audit", "action", e.Action, "user_id", e.UserID, "at", e.At)
    }
}

// Log не блокирует хендлер: если очередь полна — запись отбрасывается.
func (a *AuditLog) Log(action string, userID int) {
    select {
    case a.ch <- AuditEntry{Action: action, UserID: userID, At: time.Now()}:
    default:
        slog.Warn("audit queue full, dropping entry", "action", action, "user_id", userID)
    }
}