# scalar

A zero-dependency Scalar API reference handler for Go's `net/http` package.

Always uses the latest version of [Scalar](https://github.com/scalar/scalar) via CDN.

## Features

- Serves the Scalar API reference for your OpenAPI/Swagger spec
- Zero external dependencies — only uses Go standard library
- Always points to the latest Scalar CDN release
- Works with any framework that accepts standard `net/http` handlers

## Installation

```bash
go get github.com/oSethoum/scalar
```

## Usage

```go
import "github.com/oSethoum/scalar"
```

### Example

```go
package main

import (
	"net/http"

	"github.com/oSethoum/scalar"
)

func main() {
	http.HandleFunc("/docs", scalar.Handler(&scalar.Options{
		SpecFile:  "./docs/swagger.json",
		Layout:    scalar.LayoutClassic,
		Theme:     scalar.ThemeSolarized,
		DarkMode:  true,
		PageTitle: "My API Docs",
	}))

	http.ListenAndServe(":5000", nil)
}
```

### Spec sources

You can provide the OpenAPI spec in multiple ways:

```go
// From a local file
scalar.Handler(&scalar.Options{SpecFile: "./docs/swagger.json"})

// From a URL
scalar.Handler(&scalar.Options{SpecURL: "https://example.com/api/openapi.json"})

// As raw JSON/YAML string
scalar.Handler(&scalar.Options{SpecContent: `{"openapi":"3.0.0",...}`})

// As a map
scalar.Handler(&scalar.Options{SpecContent: map[string]interface{}{...}})
```

### Available options

| Option | Type | Description |
|--------|------|-------------|
| `CDN` | `string` | Override the Scalar CDN URL (defaults to latest) |
| `PageTitle` | `string` | HTML page title |
| `SpecFile` | `string` | Path to a local OpenAPI spec file |
| `SpecURL` | `string` | URL to a remote OpenAPI spec |
| `SpecContent` | `any` | Raw spec as string, map, or func |
| `Layout` | `Layout` | `"modern"` (default) or `"classic"` |
| `Theme` | `ThemeId` | Theme identifier (default, alternate, moon, purple, solarized, etc.) |
| `DarkMode` | `bool` | Enable dark mode |
| `IsEditable` | `bool` | Allow editing the spec in the UI |
| `ShowSidebar` | `bool` | Show the sidebar |
| `HideModels` | `bool` | Hide model schemas |
| `HideDownloadButton` | `bool` | Hide the download button |
| `SearchHotKey` | `string` | Custom search hotkey |
| `Authentication` | `string` | Authentication configuration |
| `Proxy` | `string` | Proxy URL |
| `BaseServerURL` | `string` | Base server URL |
| `CustomCss` | `string` | Custom CSS to inject |
| `PathRouting` | `string` | Path routing configuration |

### Available themes

`ThemeDefault`, `ThemeAlternate`, `ThemeMoon`, `ThemePurple`, `ThemeSolarized`, `ThemeBluePlanet`, `ThemeDeepSpace`, `ThemeSaturn`, `ThemeKepler`, `ThemeMars`, `ThemeNone`

## License

MIT
