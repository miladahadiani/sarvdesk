package service

import (
	"archive/zip"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
)

const (
	appDir     = "./data/apps"
	maxAppSize = 300 << 20
	// AppSupport is the only app that people can download without signing in.
	AppSupport = "support"
)

var (
	appNames   = map[string]string{AppSupport: "Sarvdesk", "unattended": "SarvdeskUnattended", "technician": "SarvdeskTechnician"}
	appVersion = regexp.MustCompile(`^[0-9][0-9A-Za-z.-]{0,29}$`)
	appLock    sync.Mutex
)

type AppFileService struct{}

func (s *AppFileService) AppFiles() (list []*model.AppFile) {
	DB.Order("edition").Find(&list)
	return list
}

func (s *AppFileService) AppFile(edition string) *model.AppFile {
	a := &model.AppFile{}
	DB.Where("edition = ?", edition).First(a)
	return a
}

// AppFilePath returns where the file is and the name it is saved under.
func (s *AppFileService) AppFilePath(a *model.AppFile) (path, name string) {
	return filepath.Join(appDir, a.Edition+".exe"), appNames[a.Edition] + "-" + a.Version + ".exe"
}

func (s *AppFileService) CountAppDownload(a *model.AppFile) {
	DB.Model(&model.AppFile{}).Where("id = ?", a.Id).UpdateColumn("downloads", gorm.Expr("downloads + 1"))
}

// openApp returns the app itself, also from the zip file that GitHub puts around it.
func openApp(f io.ReaderAt, size int64) (io.ReadCloser, error) {
	z, err := zip.NewReader(f, size)
	if err != nil {
		return io.NopCloser(io.NewSectionReader(f, 0, size)), nil
	}
	var found *zip.File
	for _, e := range z.File {
		if strings.HasSuffix(strings.ToLower(e.Name), ".exe") {
			if found != nil {
				return nil, errors.New("The zip file has more than one app in it. Upload the right .exe file.")
			}
			found = e
		}
	}
	if found == nil {
		return nil, errors.New("The zip file has no Windows app (.exe) in it.")
	}
	return found.Open()
}

// SaveAppFile replaces the app that everybody downloads from now on.
func (s *AppFileService) SaveAppFile(edition, version, by, ip string, upload io.ReaderAt, uploadSize int64) (*model.AppFile, error) {
	if appNames[edition] == "" {
		return nil, errors.New("Choose which app this is.")
	}
	if !appVersion.MatchString(version) {
		return nil, errors.New("Enter a version such as 1.5.5.")
	}
	content, err := openApp(upload, uploadSize)
	if err != nil {
		return nil, err
	}
	defer content.Close()
	appLock.Lock()
	defer appLock.Unlock()
	if err := os.MkdirAll(appDir, 0700); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(appDir, "upload")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(content, maxAppSize+1))
	if err != nil {
		return nil, err
	}
	if size > maxAppSize {
		return nil, errors.New("The app is larger than 300 MB.")
	}
	if _, err = pe.NewFile(tmp); err != nil {
		return nil, errors.New("This is not a Windows app (.exe).")
	}
	a := s.AppFile(edition)
	a.Edition, a.Version, a.Size, a.Sha256 = edition, version, size, hex.EncodeToString(hash.Sum(nil))
	a.By, a.At, a.Downloads = by, time.Now().Unix(), 0
	path, name := s.AppFilePath(a)
	if err = os.Rename(tmp.Name(), path); err != nil {
		return nil, err
	}
	if err = DB.Save(a).Error; err != nil {
		return nil, err
	}
	AllService.AlertService.SendAlert("app:"+a.Sha256, "new app uploaded, "+name, by+" uploaded "+name+" from "+ip+". People who download the app from now on get this file.\n\nSHA-256: "+a.Sha256)
	return a, nil
}

func (s *AppFileService) DeleteAppFile(edition string) error {
	a := s.AppFile(edition)
	if a.Id == 0 {
		return nil
	}
	path, _ := s.AppFilePath(a)
	if err := DB.Delete(a).Error; err != nil {
		return err
	}
	return os.Remove(path)
}
