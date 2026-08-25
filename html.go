package scalar

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func safeJSONConfiguration(options *Options) string {
	jsonData, _ := json.Marshal(options)
	return strings.ReplaceAll(string(jsonData), `"`, `&quot;`)
}

func specContentHandler(specContent any) string {
	switch spec := specContent.(type) {
	case func() map[string]interface{}:
		jsonData, _ := json.Marshal(spec())
		return string(jsonData)
	case map[string]interface{}:
		jsonData, _ := json.Marshal(spec)
		return string(jsonData)
	case string:
		return spec
	default:
		return ""
	}
}

func apiReferenceHTML(ctx context.Context, opts *Options) (string, error) {
	options := defaultOptions(*opts)

	if options.SpecFile != "" {
		data, err := readFile(ctx, options.SpecFile)
		if err != nil {
			return "", fmt.Errorf("reading spec file: %w", err)
		}
		options.SpecContent = string(data)
	}

	if options.SpecURL == "" && options.SpecContent == nil {
		return "", fmt.Errorf("specURL or specContent must be provided")
	}

	if options.SpecContent == nil && options.SpecURL != "" {
		content, err := fetchSpec(ctx, options.SpecURL)
		if err != nil {
			return "", err
		}
		options.SpecContent = content
	}

	pageTitle := options.PageTitle
	if pageTitle == "" {
		pageTitle = "Scalar API Reference"
	}

	themeCSS := customThemeCSS
	if options.Theme != "" {
		themeCSS = ""
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
  <head>
    <title>%s</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <style>%s</style>
  </head>
  <body>
    <script id="api-reference" type="application/json" data-configuration="%s">%s</script>
    <script src="%s"></script>
  </body>
</html>`, pageTitle, themeCSS, safeJSONConfiguration(options), specContentHandler(options.SpecContent), options.CDN), nil
}
