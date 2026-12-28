// Package samples holds invented statements for tests.
package samples

import (
	"bytes"
	"embed"
	"fmt"
	"strings"
)

//go:embed testdata
var files embed.FS

// Text returns the text of a sample.
func Text(name string) string { return string(read(name + ".txt")) }

// Locked is a PDF with the password "secret" that does not allow copying.
func Locked() []byte { return read("locked.pdf") }

func read(name string) []byte {
	body, err := files.ReadFile("testdata/" + name)
	if err != nil {
		panic(err)
	}
	return body
}

// PDF lays text out in a fixed-width font, so tests go through a real PDF.
// A form feed starts a new page.
func PDF(text string) []byte {
	escape := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>"}
	var kids []string
	for _, page := range strings.Split(text, "\f") {
		var content strings.Builder
		content.WriteString("BT /F1 8 Tf 10 TL 20 800 Td\n")
		for _, line := range strings.Split(page, "\n") {
			fmt.Fprintf(&content, "(%s) Tj T*\n", escape.Replace(line))
		}
		content.WriteString("ET")
		number := len(objects) + 1
		kids = append(kids, fmt.Sprintf("%d 0 R", number))
		objects = append(objects,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", number+1),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", content.Len(), content.String()))
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(kids))
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, body := range objects {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return out.Bytes()
}
