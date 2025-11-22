package files

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileService struct{}

func NewFileService() *FileService {
	return &FileService{}
}

func (fs *FileService) FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (fs *FileService) IsNotExistError(err error) bool {
	return os.IsNotExist(err)
}

func (fs *FileService) GetModifiedTime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

func (fs *FileService) IsFileExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}

func (fs *FileService) IsEntryExecutable(entry os.DirEntry) bool {
	if entry.IsDir() {
		return false
	}

	info, err := entry.Info()
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}

func (fs *FileService) FindExecutableInPath(name string) (string, bool) {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	for _, dir := range pathDirs {
		fullPath := filepath.Join(dir, name)
		if fs.IsFileExecutable(fullPath) {
			return fullPath, true
		}
	}

	return "", false
}

func (fs *FileService) ReadFromFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (fs *FileService) WriteToFile(path string, data []byte, perm os.FileMode) error {
	return os.WriteFile(path, data, perm)
}

func (fs *FileService) OpenFileForWriting(path string, append bool, perm os.FileMode) (*os.File, error) {
	flags := os.O_CREATE | os.O_WRONLY
	if append {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	return os.OpenFile(path, flags, perm)
}

func (fs *FileService) GetAllDirEntries(path string) ([]os.DirEntry, error) {
	return os.ReadDir(path)
}

func (fs *FileService) CreateDirectory(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

func (fs *FileService) EnsureDirectoryExists(filePath string, perm os.FileMode) error {
	dir := fs.GetFilesDirectory(filePath)
	if dir == "." || dir == "" || fs.IsDirectory(dir) {
		return nil
	}
	return fs.CreateDirectory(dir, perm)
}

func (fs *FileService) ChangeWorkingDirctory(path string) error {
	return os.Chdir(path)
}

func (fs *FileService) JoinPathElements(elements ...string) string {
	return filepath.Join(elements...)
}

func (fs *FileService) GetFilesDirectory(path string) string {
	return filepath.Dir(path)
}

func (fs *FileService) IsDirectory(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
