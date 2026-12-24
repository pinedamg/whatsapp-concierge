package ocr

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

var allowedMIMEs = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

// TesseractOCR isolates OCR in a subprocess with OMP_THREAD_LIMIT=1,
// timeout OCRTimeout, and a semaphore limiting concurrency to OCRMaxConcurrency.
type TesseractOCR struct {
	binary string
	sem    chan struct{}
}

var _ ports.OCRGateway = (*TesseractOCR)(nil)

func NewTesseractOCR(binary string) *TesseractOCR {
	if strings.TrimSpace(binary) == "" {
		binary = "tesseract"
	}
	return &TesseractOCR{
		binary: binary,
		sem:    make(chan struct{}, domain.OCRMaxConcurrency),
	}
}

func (t *TesseractOCR) ExtractText(ctx context.Context, imageBytes []byte, mimeType string) (string, error) {
	if len(imageBytes) == 0 {
		return "", nil
	}
	normMIME := strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0]))
	if normMIME != "" {
		if _, ok := allowedMIMEs[normMIME]; !ok {
			return "", domain.ErrUnsupportedMedia
		}
	}

	select {
	case t.sem <- struct{}{}:
		defer func() { <-t.sem }()
	case <-ctx.Done():
		return "", ctx.Err()
	}

	runCtx, cancel := context.WithTimeout(ctx, domain.OCRTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, t.binary, "stdin", "stdout", "-l", "spa")
	cmd.Stdin = bytes.NewReader(imageBytes)
	cmd.Env = append(os.Environ(), "OMP_THREAD_LIMIT=1")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract ocr failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}
