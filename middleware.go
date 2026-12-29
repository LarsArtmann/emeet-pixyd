//go:build linux

package main

import (
	"fmt"
	"net/http"
)

type cachingFS struct {
	handler http.Handler

	// version is the build identity the served Cache-Control headers carry;
	// each daemon's route table passes its own (buildVersion).
	version string
}

// staticCacheControl returns the Cache-Control header for static assets.
// Release builds may cache immutably — the assets are version-pinned (the
// DataStar bundle per library version, the rest is build-invariant) — while
// the dev build keeps plain max-age so edited assets are re-fetched.
func staticCacheControl(buildVersion string) string {
	if buildVersion == "dev" {
		return fmt.Sprintf("public, max-age=%d", int64(staticCacheMaxAge.Seconds()))
	}

	return fmt.Sprintf("public, max-age=%d, immutable", int64(staticCacheMaxAge.Seconds()))
}

func (c cachingFS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", staticCacheControl(c.version))
	c.handler.ServeHTTP(w, r)
}
