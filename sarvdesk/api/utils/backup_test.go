package utils

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBackupRoundTrip(t *testing.T) {
	key, err := NewBackupKey()
	if err != nil || len(key) != 39 {
		t.Fatal(key, err)
	}
	files := []BackupFile{{"server/id_ed25519", []byte("private")}, {"api/rustdeskapi.db", bytes.Repeat([]byte("row"), 100000)}}
	sealed, err := SealBackup(files, key, time.Now())
	if err != nil || bytes.Contains(sealed, []byte("private")) || bytes.Contains(sealed, []byte("id_ed25519")) {
		t.Fatal("not sealed", err)
	}
	got, err := OpenBackup(sealed, " "+strings.ToLower(strings.ReplaceAll(key, "-", " "))+"\n")
	if err != nil || len(got) != 2 || got[0].Name != files[0].Name || !bytes.Equal(got[1].Data, files[1].Data) {
		t.Fatal("did not open", err)
	}
	other, _ := NewBackupKey()
	if _, err := OpenBackup(sealed, other); !errors.Is(err, ErrBackupKey) {
		t.Error("opened with another key", err)
	}
	for _, i := range []int{len(backupMagic), len(sealed) / 2, len(sealed) - 1} {
		bad := bytes.Clone(sealed)
		bad[i] ^= 1
		if _, err := OpenBackup(bad, key); err == nil {
			t.Error("opened a changed file", i)
		}
	}
	for _, short := range [][]byte{nil, []byte("PK"), sealed[:len(backupMagic)+5]} {
		if _, err := OpenBackup(short, key); err == nil {
			t.Error("opened a short file")
		}
	}
	again, _ := SealBackup(files, key, time.Now())
	if bytes.Equal(sealed, again) {
		t.Error("two backups must not look the same")
	}
}

func TestExtractBackupStaysInside(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "out")
	os.Mkdir(filepath.Dir(dir), 0700)
	if err := ExtractBackup([]BackupFile{{"../escape", nil}}, dir); err == nil {
		t.Error("wrote outside")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "escape")); err == nil {
		t.Error("the file exists")
	}
}
