package transform

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"
)

// NameFor builds a deterministic tool name for an operation.
func NameFor(method, path, operationID string, used map[string]struct{}) string {
	var candidate string
	op := strings.TrimSpace(operationID)
	if op != "" {
		candidate = fromOperationID(op)
	} else {
		candidate = fromMethodPath(method, path)
	}
	candidate = sanitize(candidate)
	if candidate == "" {
		candidate = "op"
	}
	if len(candidate) > 64 {
		candidate = candidate[:64]
		candidate = strings.Trim(candidate, "._")
	}

	base := candidate
	if _, ok := used[base]; !ok {
		used[base] = struct{}{}
		return base
	}

	h := shortHash(method, path)
	withHash := base
	if len(withHash)+7 > 64 {
		withHash = withHash[:64-7]
		withHash = strings.Trim(withHash, "._")
	}
	withHash = withHash + "." + h
	if _, ok := used[withHash]; !ok {
		used[withHash] = struct{}{}
		return withHash
	}

	for i := 2; ; i++ {
		suffix := fmt.Sprintf(".%s.%d", h, i)
		name := base
		if len(name)+len(suffix) > 64 {
			name = name[:64-len(suffix)]
			name = strings.Trim(name, "._")
		}
		name = name + suffix
		if _, ok := used[name]; !ok {
			used[name] = struct{}{}
			return name
		}
	}
}

func fromOperationID(op string) string {
	op = strings.ReplaceAll(op, "/", "_")
	op = strings.ReplaceAll(op, " ", "_")
	op = splitCamel(op)
	var tokens []string
	var b strings.Builder
	flush := func() {
		if b.Len() == 0 {
			return
		}
		tokens = append(tokens, strings.ToLower(b.String()))
		b.Reset()
	}
	for _, r := range op {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	if len(tokens) == 0 {
		return ""
	}
	var parts []string
	for _, t := range tokens {
		for _, p := range strings.Split(t, "_") {
			if p != "" {
				parts = append(parts, p)
			}
		}
	}
	return strings.Join(parts, ".")
}

func splitCamel(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				b.WriteByte('_')
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

func fromMethodPath(method, path string) string {
	m := strings.ToLower(strings.TrimSpace(method))
	var b strings.Builder
	inBrace := false
	for _, r := range path {
		switch {
		case r == '{':
			inBrace = true
		case r == '}':
			inBrace = false
		case r == '/':
			b.WriteByte('.')
		default:
			if inBrace || !inBrace {
				b.WriteRune(r)
			}
		}
	}
	slug := sanitize(b.String())
	if slug == "" {
		return m
	}
	return m + "." + slug
}

func sanitize(s string) string {
	s = strings.ToLower(s)
	var out strings.Builder
	prevSep := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_'
		if !ok {
			if !prevSep && out.Len() > 0 {
				out.WriteByte('.')
				prevSep = true
			}
			continue
		}
		if r == '.' {
			if prevSep || out.Len() == 0 {
				continue
			}
			out.WriteByte('.')
			prevSep = true
			continue
		}
		prevSep = false
		out.WriteRune(r)
	}
	return strings.Trim(out.String(), "._")
}

func shortHash(method, path string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(method) + " " + path))
	return hex.EncodeToString(sum[:])[:6]
}
