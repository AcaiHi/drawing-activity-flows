package render

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RenderPNG converts an SVG file to a crisp PNG at the requested scale.
// Cross-platform fallback chain:
//  1. Inline `python -c` with PyMuPDF (never writes temporary .py files)
//  2. `resvg` CLI
//  3. `rsvg-convert` CLI
//  4. Headless Chromium / Edge / Chrome browser
func RenderPNG(svgPath, pngPath string, scale float64, widthPx, heightPx float64) error {
	if scale <= 0 {
		scale = 2.0
	}
	absSVG, err := filepath.Abs(svgPath)
	if err != nil {
		return fmt.Errorf("resolve svg path: %w", err)
	}
	absPNG, err := filepath.Abs(pngPath)
	if err != nil {
		return fmt.Errorf("resolve png path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absPNG), 0o755); err != nil {
		return fmt.Errorf("create png directory: %w", err)
	}

	pyErr := renderViaPyMuPDF(absSVG, absPNG, scale)
	if pyErr == nil {
		return nil
	}

	resvgErr := renderViaResvg(absSVG, absPNG, scale)
	if resvgErr == nil {
		return nil
	}

	rsvgErr := renderViaRsvgConvert(absSVG, absPNG, scale)
	if rsvgErr == nil {
		return nil
	}

	browserErr := renderViaHeadlessBrowser(absSVG, absPNG, scale, widthPx, heightPx)
	if browserErr == nil {
		return nil
	}

	return fmt.Errorf(
		"PNG export failed (no supported SVG-to-PNG backend succeeded).\n"+
			"  PyMuPDF attempt:      %v\n"+
			"  resvg attempt:        %v\n"+
			"  rsvg-convert attempt: %v\n"+
			"  browser attempt:      %v\n"+
			"Install PyMuPDF (`pip install pymupdf`), `resvg`, `librsvg` (`rsvg-convert`), or Chromium/Chrome/Edge",
		pyErr, resvgErr, rsvgErr, browserErr,
	)
}

func renderViaPyMuPDF(absSVG, absPNG string, scale float64) error {
	// Strictly inline `python -c` invocation: zero temporary .py files on disk.
	code := "import sys, pymupdf; " +
		"doc = pymupdf.open(sys.argv[1]); " +
		"page = doc[0]; " +
		"s = float(sys.argv[3]); " +
		"pix = page.get_pixmap(matrix=pymupdf.Matrix(s, s), alpha=False); " +
		"pix.save(sys.argv[2]); " +
		"doc.close()"

	var lastErr error
	for _, pyBin := range []string{"python", "python3", "py"} {
		path, err := exec.LookPath(pyBin)
		if err != nil {
			lastErr = err
			continue
		}
		var stderr bytes.Buffer
		cmd := exec.Command(path, "-c", code, absSVG, absPNG, fmt.Sprintf("%.3f", scale))
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg != "" {
				lastErr = fmt.Errorf("%s: %s", pyBin, msg)
			} else {
				lastErr = fmt.Errorf("%s: %w", pyBin, err)
			}
			continue
		}
		if info, err := os.Stat(absPNG); err == nil && info.Size() > 0 {
			return nil
		}
		lastErr = fmt.Errorf("%s exited 0 but output PNG is missing or empty", pyBin)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("python executable not found on PATH")
	}
	return lastErr
}

func renderViaResvg(absSVG, absPNG string, scale float64) error {
	bin, err := exec.LookPath("resvg")
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd := exec.Command(bin, "--zoom", fmt.Sprintf("%.3f", scale), absSVG, absPNG)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("resvg: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	if info, err := os.Stat(absPNG); err != nil || info.Size() == 0 {
		return fmt.Errorf("resvg did not produce a non-empty PNG")
	}
	return nil
}

func renderViaRsvgConvert(absSVG, absPNG string, scale float64) error {
	bin, err := exec.LookPath("rsvg-convert")
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	s := fmt.Sprintf("%.3f", scale)
	cmd := exec.Command(bin, "-z", s, "-f", "png", "-o", absPNG, absSVG)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rsvg-convert: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	if info, err := os.Stat(absPNG); err != nil || info.Size() == 0 {
		return fmt.Errorf("rsvg-convert did not produce a non-empty PNG")
	}
	return nil
}

// BrowserCandidatesForOS returns ordered headless Chromium-family candidates for a target GOOS.
func BrowserCandidatesForOS(goos string) []string {
	switch goos {
	case "windows":
		return []string{
			"msedge",
			"chrome",
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		}
	case "darwin":
		return []string{
			"google-chrome",
			"chromium",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	default:
		return []string{
			"chromium",
			"chromium-browser",
			"google-chrome",
			"google-chrome-stable",
			"microsoft-edge",
		}
	}
}

func renderViaHeadlessBrowser(absSVG, absPNG string, scale float64, widthPx, heightPx float64) error {
	var browserBin string
	for _, c := range BrowserCandidatesForOS(runtime.GOOS) {
		if p, err := exec.LookPath(c); err == nil {
			browserBin = p
			break
		}
		if _, err := os.Stat(c); err == nil {
			browserBin = c
			break
		}
	}
	if browserBin == "" {
		return fmt.Errorf("no headless browser (Edge/Chrome/Chromium) found for %s", runtime.GOOS)
	}

	w := int(math.Ceil(widthPx))
	h := int(math.Ceil(heightPx))
	if w < 200 {
		w = 800
	}
	if h < 200 {
		h = 800
	}
	fileURL := "file://" + filepath.ToSlash(absSVG)
	if runtime.GOOS == "windows" {
		fileURL = "file:///" + filepath.ToSlash(absSVG)
	}
	var stderr bytes.Buffer
	cmd := exec.Command(browserBin,
		"--headless=new",
		"--disable-gpu",
		"--hide-scrollbars",
		fmt.Sprintf("--force-device-scale-factor=%.2f", scale),
		fmt.Sprintf("--window-size=%d,%d", w, h),
		"--screenshot="+absPNG,
		fileURL,
	)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w (%s)", filepath.Base(browserBin), err, strings.TrimSpace(stderr.String()))
	}
	if info, err := os.Stat(absPNG); err != nil || info.Size() == 0 {
		return fmt.Errorf("%s did not produce a non-empty PNG", filepath.Base(browserBin))
	}
	return nil
}

// OpenFile opens the target file with the OS default viewer.
func OpenFile(targetPath string) error {
	abs, err := filepath.Abs(targetPath)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", abs)
	case "darwin":
		cmd = exec.Command("open", abs)
	default:
		cmd = exec.Command("xdg-open", abs)
	}
	return cmd.Start()
}
