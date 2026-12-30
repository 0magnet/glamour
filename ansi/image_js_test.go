package ansi

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestImagesInBrowser(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	encode := base64.StdEncoding.EncodeToString
	for name, tt := range map[string]struct {
		url   string
		shown bool
	}{
		"png":      {"data:image/png;base64," + encode(b.Bytes()), true},
		"remote":   {"https://example.com/a.png", false},
		"svg":      {"https://example.com/a.svg", false},
		"svg data": {"data:image/svg+xml;base64," + encode([]byte(`<svg width="9" height="9"/>`)), false},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := NewRenderContext(Options{ImageProtocol: ImageProtocolKitty, LoadRemoteImages: true, WordWrap: 80})
			var out bytes.Buffer
			if err := (&ImageElement{Text: "alt", URL: tt.url, Inline: true}).Render(&out, ctx); err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(out.String(), "\x1b_G"); got != tt.shown {
				t.Errorf("image shown = %v, want %v", got, tt.shown)
			}
			if got := strings.Contains(out.String(), " "+tt.url) || strings.Contains(out.String(), tt.url+"\x1b"); !tt.shown && !got {
				t.Errorf("no link in %q", out.String())
			}
		})
	}
}
