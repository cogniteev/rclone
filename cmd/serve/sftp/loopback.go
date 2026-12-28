//go:build !plan9

package sftp

import (
	"context"
	"strings"

	"github.com/rclone/rclone/cmd/serve/proxy"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/rclone/rclone/fs/config/obscure"
	"github.com/rclone/rclone/vfs/vfscommon"
)

const (
	loopbackBindAddress = "localhost:0"
	loopbackUser        = "testuser"
	loopbackPass        = "testpass"
)

// StartLoopback starts an in-process rclone serve sftp server for loopback tests.
// The returned stop function shuts the server down.
func StartLoopback(ctx context.Context, f fs.Fs) (configmap.Simple, func() error, error) {
	opt := Opt
	opt.ListenAddr = loopbackBindAddress
	opt.User = loopbackUser
	opt.Pass = loopbackPass

	w, err := newServer(ctx, f, &opt, &vfscommon.Opt, &proxy.Opt)
	if err != nil {
		return nil, nil, err
	}
	go func() {
		_ = w.Serve()
	}()

	addr := w.Addr().String()
	colon := strings.LastIndex(addr, ":")
	config := configmap.Simple{
		"host":             addr[:colon],
		"port":             addr[colon+1:],
		"user":             loopbackUser,
		"pass":             obscure.MustObscure(loopbackPass),
		"subsystem":        "sftp",
		"known_hosts_file": "none",
		"chunk_size":       "32Ki",
		"concurrency":      "64",
	}

	stop := func() error {
		return w.Shutdown()
	}
	return config, stop, nil
}