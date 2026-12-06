package netypareo

import (
	"net/url"
	"sort"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const (
	formContentTypeWin1252 = "application/x-www-form-urlencoded"
	formContentTypeUTF8    = "application/x-www-form-urlencoded; charset=UTF-8"
)

// EncodeFormWindows1252 encodes form values using Windows-1252 percent-encoding
// to match how browsers submit standard HTML forms on charset=windows-1252 pages.
func EncodeFormWindows1252(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		encKey := escapeWin1252(k)
		for _, v := range values[k] {
			if b.Len() > 0 {
				b.WriteByte('&')
			}
			b.WriteString(encKey)
			b.WriteByte('=')
			b.WriteString(escapeWin1252(v))
		}
	}
	return b.String()
}

func escapeWin1252(s string) string {
	raw := toWin1252Bytes(s)
	return url.QueryEscape(string(raw))
}

func toWin1252Bytes(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if b, ok := charmap.Windows1252.EncodeRune(r); ok {
			out = append(out, b)
		} else {
			out = append(out, '?')
		}
	}
	return out
}
