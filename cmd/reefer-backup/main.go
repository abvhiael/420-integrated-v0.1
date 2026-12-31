package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	reeferreview "github.com/420integrated/420-integrated/reefer-review"
)

func run(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: reefer-backup backup <output> label=path... | restore <archive> <new-empty-directory> | backup-publications <output> <state-file> | restore-publications <archive> <new-empty-directory>")
	}
	key, err := hex.DecodeString(strings.TrimSpace(os.Getenv("REEFER_REVIEW_BACKUP_KEY_HEX")))
	if err != nil || len(key) != 32 {
		return errors.New("REEFER_REVIEW_BACKUP_KEY_HEX must hold an externally managed 256-bit key")
	}
	switch args[0] {
	case "backup-publications":
		if len(args) != 3 {
			return errors.New("backup-publications requires output and source state file")
		}
		blob, err := reeferreview.BackupPublications(context.Background(), args[2], key)
		if err != nil {
			return err
		}
		return writeArchive(args[1], blob)
	case "backup":
		if len(args) < 4 {
			return errors.New("backup requires named source files")
		}
		sources := map[string]string{}
		for _, arg := range args[2:] {
			name, path, found := strings.Cut(arg, "=")
			if !found || name == "" || path == "" {
				return errors.New("source argument must be label=path")
			}
			if _, ok := sources[name]; ok {
				return errors.New("duplicate backup label")
			}
			sources[name] = path
		}
		blob, err := reeferreview.CreateEncryptedBackup(sources, key)
		if err != nil {
			return err
		}
		return writeArchive(args[1], blob)
	case "restore", "restore-publications":
		if len(args) != 3 {
			return errors.New("restore requires archive and new destination")
		}
		info, err := os.Stat(args[1])
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 180<<20 {
			return errors.New("archive size or file type rejected")
		}
		blob, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		if args[0] == "restore-publications" {
			_, err := reeferreview.RestorePublications(blob, key, args[2])
			return err
		}
		return reeferreview.RestoreEncryptedBackup(blob, key, args[2])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func writeArchive(path string, blob []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".reefer-backup-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(blob); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	// A hard link installs the complete file without overwriting an
	// existing archive; an interrupted temporary file is not an archive.
	if err := os.Link(f.Name(), path); err != nil {
		return err
	}
	parent, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.Sync()
}
