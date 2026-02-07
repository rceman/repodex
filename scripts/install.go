// Command install bootstraps repodex binaries and local runtime assets.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/memkit/repodex/internal/runtimecache"
	"github.com/memkit/repodex/internal/tooling"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fail("getwd", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		fail("abs", err)
	}
	buildTime := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	ldflags := fmt.Sprintf("-X github.com/memkit/repodex/internal/buildinfo.BuildTime=%s -X github.com/memkit/repodex/internal/buildinfo.SourceRoot=%s", buildTime, root)

	cmd := exec.Command("go", "install", "-ldflags", ldflags, "./cmd/repodex")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fail("go install", err)
	}

	cacheDir, err := runtimecache.TiktokenCacheDir()
	if err != nil {
		fail("resolve tokenizer cache dir", err)
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		fail("create tokenizer cache dir", err)
	}

	bootstrap := exec.Command("go", "run", "./cmd/tokenizer", "-enc", "o200k_base")
	bootstrap.Stdout = os.Stdout
	bootstrap.Stderr = os.Stderr
	bootstrap.Env = append(os.Environ(),
		"TIKTOKEN_CACHE_DIR="+cacheDir,
		"DATA_GYM_CACHE_DIR="+cacheDir,
	)
	if err := bootstrap.Run(); err != nil {
		fail("bootstrap o200k_base tokenizer cache", err)
	}

	if _, err := ensureGolangCILint(root); err != nil {
		fail("install golangci-lint", err)
	}
}

func ensureGolangCILint(root string) (string, error) {
	binDir := filepath.Join(root, ".repodex", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", err
	}
	binName := "golangci-lint"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(binDir, binName)
	if isExecutable(binPath) {
		return binPath, nil
	}

	if err := downloadGolangCILint(binDir, binPath); err == nil && isExecutable(binPath) {
		return binPath, nil
	}

	candidates := []string{
		"github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v" + tooling.GolangCILintVersion,
	}
	for _, v := range tooling.GolangCILintFallbackVersions {
		candidates = append(candidates, "github.com/golangci/golangci-lint/cmd/golangci-lint@v"+v)
	}
	var lastErr error
	for _, pkg := range candidates {
		cmd := exec.Command("go", "install", pkg)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Env = append(os.Environ(), "GOBIN="+binDir)
		if err := cmd.Run(); err != nil {
			lastErr = err
			continue
		}
		if isExecutable(binPath) {
			return binPath, nil
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("golangci-lint install failed")
}

func downloadGolangCILint(binDir string, binPath string) error {
	version := tooling.GolangCILintVersion
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	assetArch := goarch
	if goarch == "amd64" {
		assetArch = "x86_64"
	}
	if goarch == "386" {
		assetArch = "i386"
	}

	base := fmt.Sprintf("golangci-lint-%s-%s-%s", version, goos, assetArch)
	var asset string
	if goos == "windows" {
		asset = base + ".zip"
	} else {
		asset = base + ".tar.gz"
	}
	url := fmt.Sprintf("https://github.com/golangci/golangci-lint/releases/download/v%s/%s", version, asset)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", resp.Status)
	}

	if goos == "windows" {
		return extractLintZip(resp.Body, binDir, binPath)
	}
	return extractLintTarGz(resp.Body, binPath)
}

func extractLintTarGz(r io.Reader, binPath string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer func() {
		_ = gz.Close()
	}()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if !strings.HasSuffix(hdr.Name, "/golangci-lint") {
			continue
		}
		out, err := os.OpenFile(binPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, tr); err != nil {
			_ = out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("golangci-lint binary not found in archive")
}

func extractLintZip(r io.Reader, binDir string, binPath string) error {
	tmp, err := os.CreateTemp(binDir, "golangci-lint-*.zip")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()
	if _, err := io.Copy(tmp, r); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	zr, err := zip.OpenReader(tmpPath)
	if err != nil {
		return err
	}
	defer func() {
		_ = zr.Close()
	}()

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !strings.HasSuffix(f.Name, "/golangci-lint.exe") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(binPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			_ = rc.Close()
			return err
		}
		if _, err := io.Copy(out, rc); err != nil {
			_ = out.Close()
			_ = rc.Close()
			return err
		}
		if err := rc.Close(); err != nil {
			_ = out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("golangci-lint.exe not found in archive")
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0o111 != 0
}

func fail(step string, err error) {
	_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", step, err)
	os.Exit(1)
}
