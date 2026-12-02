package photo

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
)

const (
	MaxSize      = 5 << 20
	maxDimension = 8000
)

var ErrInvalid = errors.New("invalid photo")

func Save(dir string, data []byte) (string, error) {
	if len(data) == 0 || len(data) > MaxSize {
		return "", ErrInvalid
	}
	info, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || info.Width > maxDimension || info.Height > maxDimension {
		return "", ErrInvalid
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	name := hex.EncodeToString(random) + "." + format
	return name, write(dir, name, data)
}

func write(dir, name string, data []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(data)
	if err := errors.Join(err, temp.Sync(), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(dir, name))
}
