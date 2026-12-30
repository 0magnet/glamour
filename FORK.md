# 0magnet/glamour

A fork of [charmbracelet/glamour](https://github.com/charmbracelet/glamour),
whose upstream module path is now `charm.land/glamour/v2`.

Other repos import the `0magnet` branch. It has the module path
`github.com/0magnet/glamour`, and upstream releases are merged into it.
The `no-bluemonday` branch was offered upstream as
[#607](https://github.com/charmbracelet/glamour/pull/607), which is closed.

## Differences from upstream

- **No bluemonday.** `ansi/striptags.go` removes HTML tags and finds images and
  line breaks. It was compared with bluemonday and `golang.org/x/net/html` on
  random HTML. It differs only after a stray closing tag such as `</object>`,
  where bluemonday hides text that follows.
- **No remote or SVG images in js builds.** They are shown as links. The HTTP
  client, the SVG renderer and its fonts add 10 MB to a browser program.
  `ansi/image_js.go` stands in for `ansi/image_http.go` and `ansi/svg.go`.
  `downloadImage` and its test are moved out of `ansi/image.go` and
  `ansi/image_test.go`, so upstream changes to them have to be carried over.
