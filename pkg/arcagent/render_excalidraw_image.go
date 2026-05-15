package arcagent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const DefaultExcalidrawCanvasURL = "http://localhost:3939"

type ExcalidrawImageRenderOptions struct {
	CanvasURL  string
	Background *bool
	HTTPClient *http.Client
}

type excalidrawImageScene struct {
	Elements []json.RawMessage          `json:"elements"`
	Files    map[string]json.RawMessage `json:"files"`
}

// RenderExcalidrawPNG renders diagram.excalidraw.png from diagram.excalidraw via the Excalidraw canvas server.
func RenderExcalidrawPNG(workspacePath string, options ExcalidrawImageRenderOptions) error {
	return renderExcalidrawImage(workspacePath, "png", ExcalidrawPNGFilename, options)
}

// RenderExcalidrawSVG renders diagram.excalidraw.svg from diagram.excalidraw via the Excalidraw canvas server.
func RenderExcalidrawSVG(workspacePath string, options ExcalidrawImageRenderOptions) error {
	return renderExcalidrawImage(workspacePath, "svg", ExcalidrawSVGFilename, options)
}

func renderExcalidrawImage(workspacePath string, format string, filename string, options ExcalidrawImageRenderOptions) error {
	scenePath := filepath.Join(workspacePath, ExcalidrawFilename)
	if _, err := os.Stat(scenePath); os.IsNotExist(err) {
		if err := RenderExcalidraw(workspacePath); err != nil {
			return err
		}
	} else if err != nil {
		return fmt.Errorf("reading %s: %w", ExcalidrawFilename, err)
	}

	scene, err := loadExcalidrawImageScene(scenePath)
	if err != nil {
		return err
	}
	client := options.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 45 * time.Second}
	}
	baseURL := strings.TrimRight(strings.TrimSpace(options.CanvasURL), "/")
	if baseURL == "" {
		baseURL = DefaultExcalidrawCanvasURL
	}
	if err := syncExcalidrawScene(client, baseURL, scene); err != nil {
		return err
	}
	background := true
	if options.Background != nil {
		background = *options.Background
	}
	data, err := exportExcalidrawImage(client, baseURL, format, background)
	if err != nil {
		return err
	}
	output := filepath.Join(workspacePath, filename)
	if format == "svg" {
		return os.WriteFile(output, data, 0o600)
	}
	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return fmt.Errorf("decoding Excalidraw PNG export: %w", err)
	}
	return os.WriteFile(output, decoded, 0o600)
}

func loadExcalidrawImageScene(path string) (excalidrawImageScene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return excalidrawImageScene{}, fmt.Errorf("reading %s: %w", path, err)
	}
	var scene excalidrawImageScene
	if err := json.Unmarshal(data, &scene); err != nil {
		return excalidrawImageScene{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	if len(scene.Elements) == 0 {
		return excalidrawImageScene{}, fmt.Errorf("%s contains no Excalidraw elements", path)
	}
	return scene, nil
}

func syncExcalidrawScene(client *http.Client, baseURL string, scene excalidrawImageScene) error {
	body := map[string]any{
		"elements":  scene.Elements,
		"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
	}
	if err := postJSON(client, baseURL+"/api/elements/sync", body, nil); err != nil {
		return fmt.Errorf("syncing Excalidraw scene to canvas: %w", err)
	}
	if len(scene.Files) == 0 {
		return nil
	}
	files := make([]json.RawMessage, 0, len(scene.Files))
	for _, file := range scene.Files {
		files = append(files, file)
	}
	if err := postJSON(client, baseURL+"/api/files", map[string]any{"files": files}, nil); err != nil {
		return fmt.Errorf("syncing Excalidraw scene files to canvas: %w", err)
	}
	return nil
}

func exportExcalidrawImage(client *http.Client, baseURL string, format string, background bool) ([]byte, error) {
	var response struct {
		Success bool   `json:"success"`
		Format  string `json:"format"`
		Data    string `json:"data"`
		Error   string `json:"error"`
	}
	if err := postJSON(client, baseURL+"/api/export/image", map[string]any{
		"format":     format,
		"background": background,
	}, &response); err != nil {
		return nil, fmt.Errorf("exporting Excalidraw %s from canvas: %w", format, err)
	}
	if !response.Success {
		if response.Error == "" {
			response.Error = "canvas export failed"
		}
		return nil, fmt.Errorf("exporting Excalidraw %s from canvas: %s", format, response.Error)
	}
	return []byte(response.Data), nil
}

func postJSON(client *http.Client, url string, body any, target any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errorResponse struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(responseData, &errorResponse) == nil && errorResponse.Error != "" {
			return fmt.Errorf("%s", errorResponse.Error)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(responseData)))
	}
	if target == nil {
		return nil
	}
	if err := json.Unmarshal(responseData, target); err != nil {
		return err
	}
	return nil
}
