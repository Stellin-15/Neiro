package library

import (
	"path"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const unknownArtist = "Unknown artist"

// NameKey is how two spellings are recognised as one artist: lower case,
// accents removed, spaces tidied.
func NameKey(name string) string {
	// NFD splits "é" into "e" and a separate accent mark, which is then dropped.
	stripped := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(name))
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(stripped)), " "))
}

var featuring = regexp.MustCompile(`(?i)\s+[(\[]?(?:feat\.?|ft\.|featuring)\s+`)

// SplitArtists separates "A feat. B, C" into the main artist and the featured
// ones. "&" is left alone: it is often part of a band's name.
func SplitArtists(credit string) (main string, featured []string) {
	parts := featuring.Split(credit, 2)
	main = strings.TrimSpace(parts[0])
	if len(parts) == 2 {
		for _, name := range strings.Split(strings.TrimRight(parts[1], ")] "), ",") {
			if name = strings.TrimSpace(name); name != "" {
				featured = append(featured, name)
			}
		}
	}
	return main, featured
}

// clean makes text from a file safe to store: no control characters (Postgres
// refuses a zero byte) and not absurdly long.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	if runes := []rune(s); len(runes) > 300 {
		s = string(runes[:300])
	}
	return strings.TrimSpace(s)
}

// titleFromFile is used when a file has no title tag.
func titleFromFile(filename string) string {
	base := path.Base(strings.ReplaceAll(filename, `\`, "/"))
	if title := clean(strings.TrimSuffix(base, path.Ext(base))); title != "" && title != "." {
		return title
	}
	return "Untitled"
}
