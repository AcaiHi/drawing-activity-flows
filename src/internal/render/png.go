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
// Primary engine: `python -c` with PyMuPDF (never writes temporary .py files).
// Fallback engine: Microsoft Edge headless screenshot.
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

	edgeErr := renderViaEdge(absSVG, absPNG, scale, widthPx, heightPx)
	if edgeErr == nil {
		return nil
	}

	return fmt.Errorf(
		"PNG export failed (neither Python PyMuPDF nor Edge headless succeeded).\n"+
			"  PyMuPDF attempt: %v\n"+
			"  Edge attempt:    %v\n"+
			"Install PyMuPDF via `pip install pymupdf` or verify Microsoft Edge is available on PATH",
		pyErr, edgeErr,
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

func renderViaEdge(absSVG, absPNG string, scale float64, widthPx, heightPx float64) error {
	candidates := []string{
		"msedge",
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	var edgeBin string
	for _, c := range candidates {
		if p, err := exec.LookPath(c); err == nil {
			edgeBin = p
			break
		}
		if _, err := os.Stat(c); err == nil {
			edgeBin = c
			break
		}
	}
	if edgeBin == "" {
		return fmt.Errorf("msedge not found")
	}

	w := int(math.Ceil(widthPx))
	h := int(math.Ceil(heightPx))
	if w < 200 {
		w = 800
	}
	if h < 200 {
		h = 800
	}
	fileURL := "file:///" + filepath.ToSlash(absSVG)
	var stderr bytes.Buffer
	cmd := exec.Command(edgeBin,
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
		return fmt.Errorf("msedge: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	if info, err := os.Stat(absPNG); err != nil || info.Size() == 0 {
		return fmt.Errorf("msedge did not produce a non-empty PNG")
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
