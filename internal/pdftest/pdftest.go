// Package pdftest helps the tools' tests read the PDFs they make.
package pdftest

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strings"
)

var streams = regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`)

// Text is the PDF's bytes, with the text of each of its compressed streams
// inflated after them: what a test looks for is in one or the other. Since
// PDFjet 9.3.1 the structure elements of a tagged PDF, "/S /Figure" and the
// alt texts among them, are in compressed object streams, not in the
// PDF's bytes.
func Text(pdf []byte) string {
	var all strings.Builder
	all.Write(pdf)
	for _, m := range streams.FindAllSubmatch(pdf, -1) {
		r, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(r)
		all.WriteString("\n")
		all.Write(data)
	}
	return all.String()
}
