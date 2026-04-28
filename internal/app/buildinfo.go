package app

import (
	"log"
	"runtime/debug"
)

// logPagerbridgeBuild prints one line so you can confirm the binary matches your rebuild
// (VCS fields appear when built from a git checkout with default -buildvcs).
func logPagerbridgeBuild() {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		log.Print("PagerBridge: build info unavailable")
		return
	}
	rev, vcsTime := "", ""
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.time":
			vcsTime = s.Value
		}
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if rev != "" {
		log.Printf("PagerBridge: build vcs.revision=%s vcs.time=%s %s", rev, vcsTime, bi.GoVersion)
		return
	}
}
