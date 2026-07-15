package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UploadService struct {
	baseDir string
}

func NewUploadService(baseDir string) *UploadService {
	return &UploadService{baseDir: baseDir}
}

func (s *UploadService) Save(file *multipart.FileHeader) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowed[ext] {
		return "", fmt.Errorf("不支持的图片格式")
	}
	name := time.Now().Format("20060102") + "_" + uuid.NewString()[:8] + ext
	dir := filepath.Join(s.baseDir, time.Now().Format("2006/01"))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, name)
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()
	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, src); err != nil {
		return "", err
	}
	rel := strings.ReplaceAll(dst, "\\", "/")
	rel = strings.TrimPrefix(rel, strings.ReplaceAll(s.baseDir, "\\", "/")+"/")
	return rel, nil
}

func (s *UploadService) FullPath(rel string) string {
	return filepath.Join(s.baseDir, rel)
}
