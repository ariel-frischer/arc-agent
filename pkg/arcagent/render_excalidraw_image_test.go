package arcagent

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestRenderExcalidrawImageSyncsSceneAndExportsPNG(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ExcalidrawFilename), `{
  "type": "excalidraw",
  "version": 2,
  "source": "arc-agent",
  "elements": [{"id": "a", "type": "rectangle", "x": 0, "y": 0, "width": 100, "height": 50}],
  "appState": {"theme": "dark"},
  "files": {}
}`)

	var synced bool
	var exported bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/elements/sync":
			synced = true
			var body struct {
				Elements []json.RawMessage `json:"elements"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decoding sync body: %v", err)
			}
			if len(body.Elements) != 1 {
				t.Fatalf("synced elements = %d, want 1", len(body.Elements))
			}
			_, _ = w.Write([]byte(`{"success":true}`))
		case "/api/export/image":
			exported = true
			var body struct {
				Format     string `json:"format"`
				Background bool   `json:"background"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decoding export body: %v", err)
			}
			if body.Format != "png" || !body.Background {
				t.Fatalf("export body = %+v", body)
			}
			data := base64.StdEncoding.EncodeToString([]byte("png-data"))
			_, _ = w.Write([]byte(`{"success":true,"format":"png","data":"` + data + `"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	if err := RenderExcalidrawPNG(dir, ExcalidrawImageRenderOptions{CanvasURL: server.URL}); err != nil {
		t.Fatalf("rendering excalidraw png: %v", err)
	}
	if !synced || !exported {
		t.Fatalf("synced=%v exported=%v", synced, exported)
	}
	if got := readFile(t, filepath.Join(dir, ExcalidrawPNGFilename)); got != "png-data" {
		t.Fatalf("png output = %q", got)
	}
}
