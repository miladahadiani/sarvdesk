package service

import (
	"testing"
	"time"
)

func TestLastBackupSlot(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct{ schedule, now, want string }{
		{BackupDaily, "2026-12-28 17:00", "2026-12-28 03:00"},
		{BackupDaily, "2026-12-28 02:59", "2026-12-27 03:00"},
		{BackupDaily, "2027-01-01 01:00", "2026-12-31 03:00"},
		{BackupWeekly, "2026-12-28 17:00", "2026-12-27 03:00"},
		{BackupWeekly, "2026-12-27 02:00", "2026-12-20 03:00"},
		{BackupWeekly, "2026-12-27 03:00", "2026-12-27 03:00"},
	} {
		if got := lastBackupSlot(c.schedule, 3, at(c.now)); !got.Equal(at(c.want)) {
			t.Error(c, got)
		}
	}
}
