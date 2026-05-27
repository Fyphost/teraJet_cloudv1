// Package streaming implements the HLS manifest rewriter and the
// range-aware proxy used to relay segments through Fyphost.
//
// The rewriter is line-based to avoid pulling in a full m3u8 parser. HLS
// is a text format with one URI per non-tag line; that's all we need.
package streaming

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// SegmentRewriter rewrites every URI line in a m3u8 to a Fyphost-side
// URL produced by `urlFor`. Tag lines (lines starting with `#`) are
// passed through. Empty lines are passed through.
//
// The rewriter handles three URI cases:
//   1. absolute http(s) URL — passed through urlFor as-is
//   2. protocol-relative   — rebased against parent
//   3. relative path       — resolved against parent
type SegmentRewriter struct {
	// ParentURL is the URL the manifest was fetched from. Used to resolve
	// relative segment URIs.
	ParentURL *url.URL

	// URLFor returns the Fyphost-side URL for an absolute upstream URL.
	URLFor func(absoluteURL string) (string, error)
}

// Rewrite reads from r and writes the transformed manifest to w.
func (sr *SegmentRewriter) Rewrite(r io.Reader, w io.Writer) error {
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 0, 64<<10), 1<<20)
	bw := bufio.NewWriter(w)

	for scan.Scan() {
		line := scan.Bytes()
		trim := bytes.TrimSpace(line)
		switch {
		case len(trim) == 0:
			bw.Write(line)
		case trim[0] == '#':
			// Pass-through. Some EXT-X-KEY tags carry URIs in attributes;
			// we don't rewrite those in this skeleton.
			// TODO(fyphost): rewrite EXT-X-KEY URI="..." and EXT-X-MAP URI="..."
			bw.Write(line)
		default:
			abs, err := sr.absolutise(string(trim))
			if err != nil {
				return fmt.Errorf("streaming: resolve URI %q: %w", trim, err)
			}
			rewritten, err := sr.URLFor(abs)
			if err != nil {
				return fmt.Errorf("streaming: urlFor: %w", err)
			}
			bw.WriteString(rewritten)
		}
		bw.WriteByte('\n')
	}
	if err := scan.Err(); err != nil {
		return fmt.Errorf("streaming: scan: %w", err)
	}
	return bw.Flush()
}

func (sr *SegmentRewriter) absolutise(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", err
	}
	if u.IsAbs() {
		return uri, nil
	}
	if strings.HasPrefix(uri, "//") {
		return sr.ParentURL.Scheme + ":" + uri, nil
	}
	return sr.ParentURL.ResolveReference(u).String(), nil
}
