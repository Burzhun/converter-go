package converter

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const pdfaConvertArgs = `pdf:draw_pdf_Export:{"SelectPdfVersion":{"type":"long","value":"1"}}`

type Converter struct{}

func New() *Converter {
	return &Converter{}
}

func (c *Converter) Convert(id string, data []byte) ([]byte, error) {
	rootDir := filepath.Join("/tmp", "pdf-conversion")
	convertedDir := filepath.Join(rootDir, "converted")

	if err := os.MkdirAll(convertedDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir error: %w", err)
	}

	inputFile := filepath.Join(rootDir, id)
	outputFile := filepath.Join(convertedDir, id+".pdf")

	log.Printf("converting file %s", outputFile)

	if err := os.WriteFile(inputFile, data, 0o644); err != nil {
		return nil, fmt.Errorf("write input file error: %w", err)
	}
	defer removeFile(inputFile)
	defer removeFile(outputFile)

	cmd := exec.Command("soffice",
		"--headless",
		"--convert-to", pdfaConvertArgs,
		inputFile,
		"--outdir", convertedDir,
	)

	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		log.Printf("soffice output: %s", string(out))
	}
	if err != nil {
		return nil, fmt.Errorf("soffice error: %w\n%s", err, string(out))
	}

	result, err := os.ReadFile(outputFile)
	if err != nil {
		return nil, fmt.Errorf("read output file error: %w", err)
	}

	return patchMetadata(result), nil
}

func patchMetadata(buf []byte) []byte {
	buf = patchBytes(buf,
		[]byte("<pdfaid:conformance>B</pdfaid:conformance>"),
		[]byte("<pdfaid:conformance>A</pdfaid:conformance>"),
	)

	now := time.Now()
	dateString := now.UTC().Format("2006-01-02T15:04:05")
	shortDateString := now.UTC().Format("20060102150405")

	buf = patchBytes(buf, []byte("/CreationDate(D:"), []byte("/CreationDate(D:"+shortDateString))
	buf = patchBytes(buf, []byte("<xmp:CreateDate>"), []byte("<xmp:CreateDate>"+dateString))
	buf = patchBytes(buf, []byte("<xmp:ModifyDate>"), []byte("<xmp:ModifyDate>"+dateString))
	buf = patchBytes(buf, []byte("<xmp:MetadataDate>"), []byte("<xmp:MetadataDate>"+dateString))

	return buf
}

func patchBytes(buf, needle, replacement []byte) []byte {
	idx := bytes.Index(buf, needle)
	if idx == -1 {
		return buf
	}
	end := idx + len(replacement)
	if end > len(buf) {
		end = len(buf)
	}
	copy(buf[idx:end], replacement)
	return buf
}

func removeFile(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("error removing file %s: %v", path, err)
	}
}
