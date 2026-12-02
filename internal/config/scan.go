package config

import (
	"os"
	"time"
)

// ScanRecord is the gguf-radar verdict on one GGUF file. It describes the
// bytes that were scanned: a file whose size, modification time or inode has since
// changed has no verdict. Those three stand in for a content hash, which would cost
// minutes on a multi-GB file at every launch.
type ScanRecord struct {
	Verdict string    `json:"verdict"`    // CLEAN, SUSPICIOUS, MALICIOUS or ERROR (the scan could not finish)
	Radar   string    `json:"gguf_radar"` // the gguf-radar version that gave it
	SHA256  string    `json:"sha256"`
	Size    int64     `json:"size"`
	ModTime int64     `json:"mtime"` // UnixNano of the file when scanned
	Inode   uint64    `json:"inode,omitempty"`
	Time    time.Time `json:"time"`
	// Allowed is a person's choice to use a SUSPICIOUS file after reading the
	// findings. It never applies to MALICIOUS.
	Allowed  bool     `json:"allowed,omitempty"`
	Findings []string `json:"findings,omitempty"`
}

// Scan states of a file, from ScanState.
const (
	ScanClean      = "clean"
	ScanAllowed    = "allowed"     // SUSPICIOUS, used because a person allowed it
	ScanSuspicious = "suspicious"  // blocked until a person allows it
	ScanMalicious  = "malicious"   // blocked, no override
	ScanFailed     = "scan-failed" // the full scan could not finish: blocked until pill scan succeeds
	ScanUnscanned  = "unscanned"   // no verdict for these bytes: blocked until pill scan runs
)

// Stamp records the identity of the file the scan describes.
func (r *ScanRecord) Stamp(fi os.FileInfo) {
	r.Size, r.ModTime, r.Inode = fi.Size(), fi.ModTime().UnixNano(), inodeOf(fi)
}

// matches reports whether the file on disk is the one the record describes.
func (r *ScanRecord) matches(fi os.FileInfo) bool {
	return r.Size == fi.Size() && r.ModTime == fi.ModTime().UnixNano() && r.Inode == inodeOf(fi)
}

// ScanState is the scan status of the file described by fi.
func ScanState(rec *ScanRecord, fi os.FileInfo) string {
	switch {
	case rec == nil || !rec.matches(fi):
		return ScanUnscanned
	case rec.Verdict == "CLEAN":
		return ScanClean
	case rec.Verdict == "SUSPICIOUS" && rec.Allowed:
		return ScanAllowed
	case rec.Verdict == "SUSPICIOUS":
		return ScanSuspicious
	case rec.Verdict == "MALICIOUS":
		return ScanMalicious
	}
	return ScanFailed
}

// ScanUsable reports whether a file in the given scan state may be served.
func ScanUsable(state string) bool { return state == ScanClean || state == ScanAllowed }
