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
| `Theme` | `ThemeId` | Theme identifier (see below) |
| `DarkMode` | `bool` | Enable dark mode |
| `ForceDarkModeState` | `string` | Force `"dark"` or `"light"` mode |
| `HideDarkModeToggle` | `bool` | Hide the dark mode toggle |
| `IsEditable` | `bool` | Allow editing the spec in the UI |
| `ShowSidebar` | `bool` | Show the sidebar |
| `ShowOperationId` | `bool` | Show operation IDs |
| `ShowDeveloperTools` | `string` | `"never"`, `"always"`, or `"localhost"` |
| `HideModels` | `bool` | Hide model schemas |
| `HideClientButton` | `bool` | Hide the API client button |
| `HideDownloadButton` | `bool` | Hide the download button |
| `HideSearch` | `bool` | Hide the search bar |
| `HideTestRequestButton` | `bool` | Hide the test request button |
| `SearchHotKey` | `string` | Custom search hotkey |
| `Authentication` | `any` | Authentication configuration |
| `ProxyUrl` | `string` | Proxy URL for API requests |
| `OAuth2RedirectUri` | `string` | OAuth2 redirect URI |
| `BaseServerURL` | `string` | Base server URL |
| `CustomCss` | `string` | Custom CSS to inject |
| `PathRouting` | `any` | Path routing config (`{basePath: string}`) |
| `WithDefaultFonts` | `bool` | Use Scalar's default fonts |
| `DefaultHttpClient` | `any` | Default HTTP client for code samples |
| `DefaultOpenFirstTag` | `bool` | Expand the first tag by default |
| `DefaultOpenAllTags` | `bool` | Expand all tags by default |
| `PersistAuth` | `bool` | Persist authentication between sessions |
| `DocumentDownloadType` | `string` | `"none"`, `"both"`, `"yaml"`, `"json"`, or `"direct"` |
| `ExpandAllModelSections` | `bool` | Expand all model sections |
| `ExpandAllResponses` | `bool` | Expand all responses |
| `ExpandAllSchemaProperties` | `bool` | Expand all schema properties |
| `OperationTitleSource` | `string` | Use `"summary"` or `"path"` for operation titles |
| `OrderRequiredPropertiesFirst` | `bool` | Show required properties first in schemas |
| `MCP` | `any` | MCP (Model Context Protocol) config (`{name, url, disabled}`) |
| `MetaData` | `any` | SEO metadata |
| `Favicon` | `string` | Path to a favicon image |
| `HiddenClients` | `any` | HTTP clients to hide from code samples |

### Available themes

**Base themes:**
`ThemeDefault`, `ThemeAlternate`, `ThemeMoon`, `ThemePurple`, `ThemeSolarized`, `ThemeBluePlanet`, `ThemeDeepSpace`, `ThemeSaturn`, `ThemeKepler`, `ThemeMars`, `ThemeNone`, `ThemeStarlight`

**Accent variants:**
`ThemeDefaultAccent`, `ThemeAlternateAccent`, `ThemeMoonAccent`, `ThemePurpleAccent`, `ThemeSolarizedAccent`, `ThemeBluePlanetAccent`, `ThemeDeepSpaceAccent`, `ThemeSaturnAccent`, `ThemeKeplerAccent`, `ThemeMarsAccent`

## License

MIT
