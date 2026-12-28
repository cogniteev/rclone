//go:build !plan9

package sftp

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/lib/encoder"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockFileInfo struct {
	name    string
	size    int64
	mode    os.FileMode
	modTime time.Time
}

func (m mockFileInfo) Name() string       { return m.name }
func (m mockFileInfo) Size() int64        { return m.size }
func (m mockFileInfo) Mode() os.FileMode  { return m.mode }
func (m mockFileInfo) ModTime() time.Time { return m.modTime }
func (m mockFileInfo) IsDir() bool        { return m.mode.IsDir() }
func (m mockFileInfo) Sys() any           { return nil }

func TestDirEntriesFromInfos(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := &Fs{
		opt: Options{Enc: encoder.Display},
	}
	now := time.Unix(1700000000, 0)
	infos := []os.FileInfo{
		mockFileInfo{name: "dirA", mode: os.ModeDir | 0o755, modTime: now},
	}
	entries, err := f.dirEntriesFromInfos(ctx, "parent", infos)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "parent/dirA", entries[0].Remote())
	_, ok := entries[0].(fs.Directory)
	assert.True(t, ok)
}