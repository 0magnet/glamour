//go:build !js

package ansi

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestRemoteImageSizeLimit(t *testing.T) {
	t.Run("declared content length", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			// Announce more bytes than the limit allows; the download must
			// be rejected without reading the body.
			w.Header().Set("Content-Length", strconv.Itoa(maxRemoteImageBytes+1))
			_, _ = io.WriteString(w, "x")
		}))
		defer srv.Close()

		out, _ := renderImage(t,
			Options{ImageProtocol: ImageProtocolKitty, LoadRemoteImages: true, BaseURL: srv.URL + "/"}, "![](img.png)")
		if strings.Contains(out, "\x1b_G") {
			t.Errorf("expected oversized remote image to be skipped, got: %q", out)
		}
	})

	t.Run("streamed body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			// Stream more bytes than the limit allows without declaring the
			// size; the download must be cut off at the limit.
			_, _ = io.Copy(w, bytes.NewReader(make([]byte, maxRemoteImageBytes+1024)))
		}))
		defer srv.Close()

		out, _ := renderImage(t,
			Options{ImageProtocol: ImageProtocolKitty, LoadRemoteImages: true, BaseURL: srv.URL + "/"}, "![](img.png)")
		if strings.Contains(out, "\x1b_G") {
			t.Errorf("expected oversized remote image to be skipped, got: %q", out)
		}
	})
}
