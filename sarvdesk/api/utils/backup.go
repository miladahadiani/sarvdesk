package utils

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	backupMagic   = "SARVDESK-BACKUP-1\n"
	backupSalt    = 16
	backupMaxOpen = 4 << 30
)

var ErrBackupKey = errors.New("The backup key is wrong, or the file is damaged.")

type BackupFile struct {
	Name string
	Data []byte
}

// NewBackupKey returns 160 random bits in groups that can be read out loud.
func NewBackupKey() (string, error) {
	b, err := randomBytes(20)
	if err != nil {
		return "", err
	}
	s := totpEncoding.EncodeToString(b)
	var groups []string
	for ; s != ""; s = s[4:] {
		groups = append(groups, s[:4])
	}
	return strings.Join(groups, "-"), nil
}

func backupCipher(key string, salt []byte) (cipher.AEAD, error) {
	key = strings.ToUpper(strings.Join(strings.FieldsFunc(key, func(r rune) bool { return r == '-' || r == ' ' || r == '\n' || r == '\r' || r == '\t' }), ""))
	// Keys are 160 random bits, never chosen by a person, so a slow function would add nothing.
	k, err := hkdf.Key(sha256.New, []byte(key), salt, backupMagic, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// SealBackup packs the files into one encrypted file.
func SealBackup(files []BackupFile, key string, at time.Time) ([]byte, error) {
	var packed bytes.Buffer
	gz := gzip.NewWriter(&packed)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{Name: f.Name, Mode: 0600, Size: int64(len(f.Data)), ModTime: at}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	head, err := randomBytes(backupSalt + 12)
	if err != nil {
		return nil, err
	}
	aead, err := backupCipher(key, head[:backupSalt])
	if err != nil {
		return nil, err
	}
	out := append([]byte(backupMagic), head...)
	return aead.Seal(out, head[backupSalt:], packed.Bytes(), []byte(backupMagic)), nil
}

func IsBackup(data []byte) bool {
	return bytes.HasPrefix(data, []byte(backupMagic)) && len(data) > len(backupMagic)+backupSalt+12+16
}

// OpenBackup decrypts a backup. Nothing is returned unless the whole file is genuine.
func OpenBackup(data []byte, key string) ([]BackupFile, error) {
	if !IsBackup(data) {
		return nil, errors.New("This is not a Sarvdesk backup.")
	}
	data = data[len(backupMagic):]
	aead, err := backupCipher(key, data[:backupSalt])
	if err != nil {
		return nil, err
	}
	packed, err := aead.Open(nil, data[backupSalt:backupSalt+12], data[backupSalt+12:], []byte(backupMagic))
	if err != nil {
		return nil, ErrBackupKey
	}
	gz, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	var files []BackupFile
	tr := tar.NewReader(io.LimitReader(gz, backupMaxOpen))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files = append(files, BackupFile{h.Name, b})
	}
}

// ExtractBackup writes the files of a backup into a new directory.
func ExtractBackup(files []BackupFile, dir string) error {
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	for _, f := range files {
		if !filepath.IsLocal(f.Name) {
			return fmt.Errorf("unexpected name in the backup: %q", f.Name)
		}
		p := filepath.Join(dir, f.Name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Data, 0600); err != nil {
			return err
		}
	}
	return nil
}
