package webassets

import "embed"

// Files embeds the server-rendered templates and static assets shipped with the app.
//
//go:embed templates static
var Files embed.FS
