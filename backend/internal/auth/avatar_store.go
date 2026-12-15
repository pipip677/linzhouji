package auth

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/pipip677/linzhouji/internal/apperr"
)

const MaxAvatarBytes = 2 << 20

var avatarFilename = regexp.MustCompile(`^[1-9][0-9]*-[0-9a-f]{32}\.(jpg|png)$`)

// AvatarStore 保存重新编码的图片，文件与 SQLite 使用同一个持久数据卷。
type AvatarStore struct {
	dir       string
	publicURL string
}

func NewAvatarStore(dir, publicURL string) (*AvatarStore, error) {
	u, err := url.Parse(publicURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return nil, fmt.Errorf("头像公开 API 地址需为完整 HTTP(S) URL")
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, err
	}
	return &AvatarStore{dir: dir, publicURL: strings.TrimRight(publicURL, "/") + "/v1/avatars/"}, nil
}

func (s *AvatarStore) Save(userID int64, src io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(src, MaxAvatarBytes+1))
	if err != nil {
		return "", err
	}
	badImage := &apperr.Error{Code: "BAD_REQUEST", Message: "头像需为不超过 2 MiB 的 JPEG 或 PNG 图片，尺寸不超过 4096×4096"}
	if len(data) > MaxAvatarBytes || userID <= 0 {
		return "", badImage
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 {
		return "", badImage
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", badImage
	}
	// 重新编码去除附带内容，不信任上传者提供的扩展名和 MIME。
	var encoded bytes.Buffer
	ext := "png"
	if format == "jpeg" {
		ext = "jpg"
		err = jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 90})
	} else {
		err = png.Encode(&encoded, img)
	}
	if err != nil {
		return "", err
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%d-%s.%s", userID, hex.EncodeToString(id), ext)
	file, err := os.OpenFile(filepath.Join(s.dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0640)
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(encoded.Bytes())
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(filepath.Join(s.dir, name))
		if writeErr != nil {
			return "", writeErr
		}
		return "", closeErr
	}
	return s.publicURL + name, nil
}

func (s *AvatarStore) Path(name string) (string, bool) {
	if !avatarFilename.MatchString(name) {
		return "", false
	}
	return filepath.Join(s.dir, name), true
}

func (s *AvatarStore) Owns(userID int64, avatarURL string) bool {
	if !strings.HasPrefix(avatarURL, s.publicURL) {
		return false
	}
	name := strings.TrimPrefix(avatarURL, s.publicURL)
	path, ok := s.Path(name)
	if !ok || !strings.HasPrefix(name, strconv.FormatInt(userID, 10)+"-") {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
