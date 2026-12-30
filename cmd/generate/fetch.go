package main

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"golang.org/x/sync/errgroup"
)

const (
	originalURL = "https://api.pixellab.ai/v2/openapi.json"
	llmsURL     = "https://api.pixellab.ai/v2/llms.txt"
	llmsPath    = "api/llms.txt"
)

// isClaudeCode is set in a Claude Code session, whose sandbox may not reach PixelLab, and isCI in CI, where a change
// upstream would fail make verify on a pull request that has nothing to do with it: both use the copies in api/ as
// they are.
var (
	isClaudeCode = os.Getenv("CLAUDECODE") != ""
	isCI         = os.Getenv("CI") != ""
)

// fetchUpstream replaces the copies of PixelLab's specification and LLM documentation in api/ with their newest
// versions. The specification is indented, so that a diff of it shows what changed upstream.
func fetchUpstream(ctx context.Context) error {
	if isClaudeCode || isCI {
		return nil
	}

	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error { return fetch(ctx, originalURL, originalPath, indent) })
	eg.Go(func() error { return fetch(ctx, llmsURL, llmsPath, verbatim) })

	return eg.Wait()
}

// fetch writes what url serves to path, as conv turns it, and keeps the copy where the server refuses the request.
func fetch(ctx context.Context, url, path string, conv func([]byte) ([]byte, error)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	rsp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	switch rsp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden:
		// Some hosts refuse the server devtool's scheduled runs use, while answering any other.
		log.Printf("%s: %s, so %s stays as it is", url, rsp.Status, path)
		return nil
	default:
		return fmt.Errorf("%s: %s", url, rsp.Status)
	}

	b, err := io.ReadAll(rsp.Body)
	if err != nil {
		return err
	}

	if b, err = conv(b); err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}

	return os.WriteFile(path, b, 0o644)
}

// indent indents a JSON document and ends it with a newline.
func indent(b []byte) ([]byte, error) {
	v := jsontext.Value(b)
	if err := v.Indent(jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}

	return append(v, '\n'), nil
}

// verbatim returns b as it is.
func verbatim(b []byte) ([]byte, error) { return b, nil }
