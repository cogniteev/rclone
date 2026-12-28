//go:build !windows && !darwin && !plan9

package sftp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/rclone/rclone/backend/local"
	servesftp "github.com/rclone/rclone/cmd/serve/sftp"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newLoopbackSFTP(t *testing.T) fs.Fs {
	t.Helper()
	ctx := context.Background()
	root, err := fs.NewFs(ctx, t.TempDir())
	require.NoError(t, err)

	config, stop, err := servesftp.StartLoopback(ctx, root)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, stop())
	})

	m := configmap.Simple{}
	for k, v := range config {
		m.Set(k, v)
	}

	f, err := NewFs(ctx, "loopback", "", m)
	require.NoError(t, err)
	return f
}

// TestListPEndOfDirectory covers normal EOF from batched Readdir (empty root and
// after entries) against an in-process serve sftp server.
func TestListPEndOfDirectory(t *testing.T) {
	ctx := context.Background()
	f := newLoopbackSFTP(t).(*Fs)

	err := f.ListP(ctx, "", func(entries fs.DirEntries) error {
		assert.Empty(t, entries)
		return nil
	})
	require.NoError(t, err, "empty directory should list successfully through batched readdir EOF")
}

func TestListPEndOfDirectoryAfterEntries(t *testing.T) {
	ctx := context.Background()
	rootDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "one.txt"), []byte("x"), 0o644))

	rootFs, err := fs.NewFs(ctx, rootDir)
	require.NoError(t, err)
	config, stop, err := servesftp.StartLoopback(ctx, rootFs)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stop()) })
	m := configmap.Simple{}
	for k, v := range config {
		m.Set(k, v)
	}
	f, err := NewFs(ctx, "loopback", "", m)
	require.NoError(t, err)

	var remotes []string
	err = f.(*Fs).ListP(ctx, "", func(entries fs.DirEntries) error {
		for _, e := range entries {
			remotes = append(remotes, e.Remote())
		}
		return nil
	})
	require.NoError(t, err)
	assert.Contains(t, remotes, "one.txt")
}