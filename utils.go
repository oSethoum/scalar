package scalar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func fetchSpec(ctx context.Context, specURL string) (string, error) {
	if strings.HasPrefix(specURL, "http") {
		return fetchContentFromURL(ctx, specURL)
	}

	fileURL, err := ensureFileURL(specURL)
	if err != nil {
		return "", err
	}

	data, err := readFileFromURL(ctx, fileURL)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func readFile(ctx context.Context, filePath string) ([]byte, error) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("resolving path: %w", err)
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", abs, err)
	}

	return data, nil
}

func fetchContentFromURL(ctx context.Context, fileURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching %s: %w", fileURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetching %s: status %d", fileURL, resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response body: %w", err)
	}

	return string(content), nil
}

func readFileFromURL(ctx context.Context, fileURL string) ([]byte, error) {
	parsedURL, err := url.Parse(fileURL)
	if err != nil {
		return nil, fmt.Errorf("parsing URL: %w", err)
	}

	if parsedURL.Scheme != "file" {
		return nil, errors.New("unsupported URL scheme: " + parsedURL.Scheme)
	}

	return os.ReadFile(parsedURL.Path)
}

func ensureFileURL(filePath string) (string, error) {
	if path, ok := strings.CutPrefix(filePath, "file://"); ok {
		if !filepath.IsAbs(path) {
			cwd, err := os.Getwd()
			if err != nil {
				return "", fmt.Errorf("getting working directory: %w", err)
			}
			return "file://" + filepath.Join(cwd, path), nil
		}
		return filePath, nil
	}

	if filepath.IsAbs(filePath) {
		return "file://" + filePath, nil
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getting working directory: %w", err)
	}
	return "file://" + filepath.Join(cwd, filePath), nil
}
