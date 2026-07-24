package move

import (
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"

    fsutils "github.com/Dynatrace/dynatrace-bootstrapper/pkg/utils/fs"
    "github.com/go-logr/logr"
    "golang.org/x/sys/unix"
)

const (
    noPermissionsMask = 0000
)

type CopyFunc func(log logr.Logger, from, to string) error

var _ CopyFunc = SimpleCopy

func SimpleCopy(log logr.Logger, from, to string) error {
    log.Info("starting to copy (simple)", "from", from, "to", to)

    oldUmask := unix.Umask(noPermissionsMask)
    defer unix.Umask(oldUmask)

    err := fsutils.CopyFolder(log, from, to)
    if err != nil {
        log.Error(err, "error moving folder")

        return err
    }

    log.Info("successfully copied (simple)", "from", from, "to", to)

    return nil
}

// CopyFile copies a file from src to dst ensuring both paths are within baseDir.
func CopyFile(baseDir, src, dst string) error {
    srcPath, err := filepath.Abs(filepath.Clean(src))
    if err != nil {
        return fmt.Errorf("invalid source path: %w", err)
    }
    dstPath, err := filepath.Abs(filepath.Clean(dst))
    if err != nil {
        return fmt.Errorf("invalid destination path: %w", err)
    }
    baseAbs, err := filepath.Abs(filepath.Clean(baseDir))
    if err != nil {
        return fmt.Errorf("invalid base directory: %w", err)
    }

    // Ensure paths are within base directory
    if !strings.HasPrefix(srcPath, baseAbs+string(os.PathSeparator)) && srcPath != baseAbs {
        return fmt.Errorf("source path %s is outside of allowed directory", srcPath)
    }
    if !strings.HasPrefix(dstPath, baseAbs+string(os.PathSeparator)) && dstPath != baseAbs {
        return fmt.Errorf("destination path %s is outside of allowed directory", dstPath)
    }

    // Ensure destination directory exists
    if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
        return err
    }

    in, err := os.Open(srcPath)
    if err != nil {
        return err
    }
    defer in.Close()

    out, err := os.Create(dstPath)
    if err != nil {
        return err
    }
    defer func() {
        cerr := out.Close()
        if err == nil {
            err = cerr
        }
    }()

    if _, err = io.Copy(out, in); err != nil {
        return err
    }

    // Preserve permissions
    if info, err := os.Stat(srcPath); err == nil {
        _ = os.Chmod(dstPath, info.Mode())
    }

    return nil
}
