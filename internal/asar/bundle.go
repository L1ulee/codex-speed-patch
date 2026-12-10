package asar

import (
	"fmt"
	"os"
)

// Bundle treats the main process and optional separate webview as one rule set.
// Each entry retains its owner; archive rewriting still operates on one index.
type Bundle struct{ Archives []*Archive }

func OpenBundle(mainPath, webviewPath string) (*Bundle, error) {
	b := &Bundle{}
	for _, path := range []string{mainPath, webviewPath} {
		if path == "" {
			continue
		}
		a, err := Open(path)
		if err != nil {
			return nil, err
		}
		b.Archives = append(b.Archives, a)
	}
	return b, nil
}

func (b *Bundle) Probe() (*ProbeResult, error) { return probeArchives(b.Archives) }

// PatchCopies verifies the complete set before any caller activates the files.
// Unchanged archives keep their original paths during joint verification.
func (b *Bundle) PatchCopies(suffix string) (_ map[string]*PatchResult, err error) {
	if suffix == "" {
		return nil, fmt.Errorf("archive copy suffix is empty")
	}
	probe, err := b.Probe()
	if err != nil {
		return nil, err
	}
	if (probe.Status != StatusOriginal && probe.Status != StatusPartial) || len(probe.Candidates) == 0 {
		return nil, fmt.Errorf("ASAR bundle is not uniquely patchable: %s", probe.Status)
	}
	results := make(map[string]*PatchResult)
	defer func() {
		if err != nil {
			for path := range results {
				_ = os.Remove(path + suffix)
			}
		}
	}()
	verified := &Bundle{}
	for _, a := range b.Archives {
		part := &ProbeResult{TargetPath: probe.TargetPath, TargetPaths: probe.TargetPaths}
		for _, c := range probe.Candidates {
			if c.Entry.ArchivePath == a.Path {
				part.Candidates = append(part.Candidates, c)
			}
		}
		if len(part.Candidates) == 0 {
			verified.Archives = append(verified.Archives, a)
			continue
		}
		result, e := rewritePatchedArchive(a, part, a.Path+suffix, true)
		if e != nil {
			return nil, e
		}
		results[a.Path] = result
		next, e := Open(a.Path + suffix)
		if e != nil {
			return nil, e
		}
		verified.Archives = append(verified.Archives, next)
	}
	check, err := verified.Probe()
	if err != nil {
		return nil, err
	}
	if check.Status != StatusPatched {
		return nil, fmt.Errorf("complete bundle patch verification returned %s", check.Status)
	}
	return results, nil
}
