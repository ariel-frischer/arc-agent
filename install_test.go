package arcagent_test

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallerWarnsWhenInstalledBinaryIsShadowedOnPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("installer is for Unix-like shells")
	}

	tmpDir := t.TempDir()
	installDir := filepath.Join(tmpDir, "install")
	shadowDir := filepath.Join(tmpDir, "shadow")
	binDir := filepath.Join(tmpDir, "bin")
	for _, dir := range []string{installDir, shadowDir, binDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create %s: %v", dir, err)
		}
	}

	writeExecutable(t, filepath.Join(shadowDir, "arc-agent"), "#!/bin/sh\necho 'arc-agent dev'\n")

	archivePath := filepath.Join(tmpDir, "arc-agent.tar.gz")
	writeReleaseArchive(t, archivePath)
	writeFakeCurl(t, filepath.Join(binDir, "curl"), archivePath)

	path := strings.Join([]string{
		shadowDir,
		installDir,
		binDir,
		os.Getenv("PATH"),
	}, string(os.PathListSeparator))

	cmd := exec.Command("sh", "install.sh")
	cmd.Env = append(os.Environ(),
		"ARC_AGENT_INSTALL_DIR="+installDir,
		"ARC_AGENT_VERSION=v9.9.9",
		"PATH="+path,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("install.sh failed: %v\n%s", err, output)
	}

	rendered := string(output)
	if !strings.Contains(rendered, "PATH resolves arc-agent to "+filepath.Join(shadowDir, "arc-agent")) {
		t.Fatalf("installer did not warn about shadowed binary:\n%s", rendered)
	}
	if !strings.Contains(rendered, "Run the installed binary directly:") {
		t.Fatalf("installer did not print direct verification guidance:\n%s", rendered)
	}
}

func TestInstallerWarnsWhenUpToDateInstallIsShadowedOnPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("installer is for Unix-like shells")
	}

	tmpDir := t.TempDir()
	installDir := filepath.Join(tmpDir, "install")
	shadowDir := filepath.Join(tmpDir, "shadow")
	for _, dir := range []string{installDir, shadowDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create %s: %v", dir, err)
		}
	}

	writeExecutable(t, filepath.Join(installDir, "arc-agent"), "#!/bin/sh\necho 'arc-agent 9.9.9'\n")
	writeExecutable(t, filepath.Join(shadowDir, "arc-agent"), "#!/bin/sh\necho 'arc-agent dev'\n")

	path := strings.Join([]string{
		shadowDir,
		installDir,
		os.Getenv("PATH"),
	}, string(os.PathListSeparator))

	cmd := exec.Command("sh", "install.sh")
	cmd.Env = append(os.Environ(),
		"ARC_AGENT_INSTALL_DIR="+installDir,
		"ARC_AGENT_VERSION=v9.9.9",
		"PATH="+path,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("install.sh failed: %v\n%s", err, output)
	}

	rendered := string(output)
	if !strings.Contains(rendered, "Already up-to-date") {
		t.Fatalf("installer did not detect up-to-date install:\n%s", rendered)
	}
	if !strings.Contains(rendered, "PATH resolves arc-agent to "+filepath.Join(shadowDir, "arc-agent")) {
		t.Fatalf("installer did not warn about shadowed up-to-date binary:\n%s", rendered)
	}
	if !strings.Contains(rendered, "Run the installed binary directly:") {
		t.Fatalf("installer did not print direct verification guidance:\n%s", rendered)
	}
}

func writeReleaseArchive(t *testing.T, archivePath string) {
	t.Helper()

	file, err := os.Create(archivePath)
	if err != nil {
		t.Fatalf("create archive: %v", err)
	}

	gzipWriter := gzip.NewWriter(file)

	tarWriter := tar.NewWriter(gzipWriter)

	body := []byte("#!/bin/sh\necho 'arc-agent 9.9.9'\n")
	header := &tar.Header{
		Name: "arc-agent",
		Mode: 0o755,
		Size: int64(len(body)),
	}
	if err := tarWriter.WriteHeader(header); err != nil {
		t.Fatalf("write archive header: %v", err)
	}
	if _, err := tarWriter.Write(body); err != nil {
		t.Fatalf("write archive body: %v", err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close tar writer: %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("close gzip writer: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
}

func writeFakeCurl(t *testing.T, path string, archivePath string) {
	t.Helper()

	script := `#!/bin/sh
set -eu
out=""
while [ "$#" -gt 0 ]; do
    case "$1" in
        -o)
            out="$2"
            shift 2
            ;;
        *)
            shift
            ;;
    esac
done
if [ -z "$out" ]; then
    exit 22
fi
case "$out" in
    */checksums.txt) exit 22 ;;
    *) cp "$ARC_AGENT_TEST_ARCHIVE" "$out" ;;
esac
`
	writeExecutable(t, path, script)
	t.Setenv("ARC_AGENT_TEST_ARCHIVE", archivePath)
}

func writeExecutable(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(contents), 0o755); err != nil {
		t.Fatalf("write executable %s: %v", path, err)
	}
}
