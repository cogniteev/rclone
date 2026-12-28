//go:build !plan9

package sftp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	"github.com/rclone/rclone/fs/list"
)

// listBatchSize is how many directory entries to read per READDIR batch from the server.
const listBatchSize = 100

// ListP lists the objects and directories in dir, calling callback for each
// tranche of entries read from the server without buffering the whole directory.
func (f *Fs) ListP(ctx context.Context, dir string, callback fs.ListRCallback) (err error) {
	sftpDir := f.remotePath(dir)
	if sftpDir == "" {
		sftpDir = "."
	}
	c, err := f.getSftpConnection(ctx)
	if err != nil {
		return fmt.Errorf("ListP: %w", err)
	}
	defer func() {
		f.putSftpConnection(&c, err)
	}()

	d, err := c.sftpClient.OpenDir(sftpDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fs.ErrorDirNotFound
		}
		return fmt.Errorf("error listing %q: %w", dir, err)
	}
	defer func() { _ = d.Close() }()

	helper := list.NewHelper(callback)
	for {
		var infos []os.FileInfo
		infos, err = d.ReaddirContext(ctx, listBatchSize)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("error listing %q: %w", dir, err)
		}
		if len(infos) == 0 {
			break
		}
		var entries fs.DirEntries
		entries, err = f.dirEntriesFromInfos(ctx, dir, infos)
		if err != nil {
			return err
		}
		accounting.Stats(ctx).Listed(int64(len(entries)))
		for _, entry := range entries {
			if err = helper.Add(entry); err != nil {
				return err
			}
		}
	}
	err = helper.Flush()
	return err
}

// ListR lists objects and directories recursively, reading each directory in
// batches via ListP instead of loading entire directories before descending.
func (f *Fs) ListR(ctx context.Context, dir string, callback fs.ListRCallback) error {
	helper := list.NewHelper(callback)
	dirs := []string{dir}
	for len(dirs) > 0 {
		current := dirs[0]
		dirs = dirs[1:]
		err := f.ListP(ctx, current, func(entries fs.DirEntries) error {
			for _, entry := range entries {
				if _, isDir := entry.(fs.Directory); isDir {
					dirs = append(dirs, entry.Remote())
				}
				if err := helper.Add(entry); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return helper.Flush()
}

// dirEntriesFromInfos converts a batch of os.FileInfo from an SFTP directory read
// into rclone DirEntries, including symlink target stat when appropriate.
func (f *Fs) dirEntriesFromInfos(ctx context.Context, dir string, infos []os.FileInfo) (entries fs.DirEntries, err error) {
	for _, info := range infos {
		remote := pathJoinDir(dir, f.opt.Enc.ToStandardName(info.Name()))
		// If file is a symlink (not a regular file is the best cross platform test we can do), do a stat to
		// pick up the size and type of the destination, instead of the size and type of the symlink.
		if !info.Mode().IsRegular() && !info.IsDir() {
			if f.opt.SkipLinks {
				continue
			}
			oldInfo := info
			info, err = f.stat(ctx, remote)
			if err != nil {
				if !os.IsNotExist(err) {
					fs.Errorf(remote, "stat of non-regular file failed: %v", err)
				}
				info = oldInfo
			}
		}
		if info.IsDir() {
			entries = append(entries, fs.NewDir(remote, info.ModTime()))
		} else {
			o := &Object{
				fs:     f,
				remote: remote,
			}
			o.setMetadata(info)
			entries = append(entries, o)
		}
	}
	return entries, nil
}

// pathJoinDir joins a parent rclone directory path with an entry name.
func pathJoinDir(dir, name string) string {
	if dir == "" {
		return name
	}
	return path.Join(dir, name)
}