package openapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
)

const (
	DefaultMaxBytes = 10 * 1024 * 1024
	DefaultTimeout  = 30 * time.Second
)

type LoadResult struct {
	Doc      *openapi3.T
	Raw      []byte
	SpecHash string
	Source   string
}

func Load(spec string, maxBytes int64, timeout time.Duration) (*LoadResult, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	var raw []byte
	var err error
	src := spec
	if strings.HasPrefix(spec, "http://") || strings.HasPrefix(spec, "https://") {
		raw, err = fetchURL(spec, maxBytes, timeout)
		if err != nil {
			return nil, err
		}
	} else {
		info, statErr := os.Stat(spec)
		if statErr != nil {
			return nil, fmt.Errorf("open spec: %w", statErr)
		}
		if info.Size() > maxBytes {
			return nil, fmt.Errorf("spec file exceeds size limit (%d bytes > %d)", info.Size(), maxBytes)
		}
		raw, err = os.ReadFile(spec)
		if err != nil {
			return nil, fmt.Errorf("read spec: %w", err)
		}
	}

	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("spec exceeds size limit (%d bytes > %d)", len(raw), maxBytes)
	}

	sum := sha256.Sum256(raw)
	hash := "sha256:" + hex.EncodeToString(sum[:])

	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	doc, err := loader.LoadFromData(raw)
	if err != nil {
		// detect swagger 2
		if bytes.Contains(raw, []byte(`"swagger"`)) || bytes.Contains(raw, []byte("swagger:")) {
			return nil, fmt.Errorf("swagger 2.0 is not supported; convert to OpenAPI 3.x first: %w", err)
		}
		return nil, fmt.Errorf("parse openapi: %w", err)
	}
	if doc.OpenAPI == "" {
		return nil, fmt.Errorf("missing openapi version field (need 3.0.x or 3.1.x)")
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.") {
		return nil, fmt.Errorf("unsupported openapi version %q (need 3.x)", doc.OpenAPI)
	}
	if err := doc.Validate(loader.Context); err != nil {
		// soft: still allow generation with warning path — v0.1 returns error for invalid
		return nil, fmt.Errorf("validate openapi: %w", err)
	}

	return &LoadResult{
		Doc:      doc,
		Raw:      raw,
		SpecHash: hash,
		Source:   src,
	}, nil
}

func fetchURL(url string, maxBytes int64, timeout time.Duration) ([]byte, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch url: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch url: HTTP %s", resp.Status)
	}
	limited := io.LimitReader(resp.Body, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("remote spec exceeds size limit (%d)", maxBytes)
	}
	return data, nil
}
