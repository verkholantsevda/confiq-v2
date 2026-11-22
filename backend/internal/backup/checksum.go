package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const checksumSuffix = ".sha256"

func checksumPath(path string) string {
	return path + checksumSuffix
}

func fileChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func readChecksum(path string) (string, error) {
	data, err := os.ReadFile(checksumPath(path))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

func writeChecksum(path string) error {
	sum, err := fileChecksum(path)
	if err != nil {
		return err
	}

	return os.WriteFile(checksumPath(path), []byte(sum+"\n"), 0644)
}

func removeChecksum(path string) error {
	if err := os.Remove(checksumPath(path)); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

// verifyChecksum защищает от подмены или повреждения файла бэкапа на диске.
// Для старых бэкапов без ".sha256" проверка пропускается: они получают
// чексумму при запуске сервиса (adoptChecksums).
func verifyChecksum(path string) error {
	expected, err := readChecksum(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return err
	}

	if expected == "" {
		return nil
	}

	actual, err := fileChecksum(path)
	if err != nil {
		return err
	}

	if !strings.EqualFold(actual, expected) {
		return ErrChecksumMismatch
	}

	return nil
}

// adoptChecksums создаёт чексуммы для бэкапов, сделанных до появления этой
// проверки, чтобы в дальнейшем их нельзя было незаметно подменить.
func adoptChecksums(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !backupNamePattern.MatchString(entry.Name()) {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if _, err := os.Stat(checksumPath(path)); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}

		if err := writeChecksum(path); err != nil {
			return err
		}
	}

	return nil
}
