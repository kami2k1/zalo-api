package client

import (
	"runtime"

	"github.com/kami2k1/zalo-api/internal/endpoints"
)

// PC passes the installed version and host type to the renderer before
// consulting the cached ones. Restoring a session must not downgrade the
// feature request to the version that originally created that session.
func (cfg Config) restoreClientVersions(registry *endpoints.Registry, snapshot SessionSnapshot) {
	if cfg.DesktopVersion <= 0 {
		registry.RestoreVersions(snapshot.ZPWVersion, snapshot.ZPWType, snapshot.LoginType)
		return
	}
	platform := desktopClientType(runtime.GOOS)
	registry.SetVersions(cfg.DesktopVersion, platform, platform)
}

func desktopClientType(platform string) int {
	switch platform {
	case "darwin":
		return 23
	case "linux":
		return 25
	default:
		return endpoints.DefaultLoginType
	}
}
