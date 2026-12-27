package rich

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

var ErrOffice = errors.New("cannot extract Office document text")

// Read only known XML parts. Never extract archive entries to disk, follow
// relationships outside the archive, run macros, or evaluate formulas.
func officeText(ctx context.Context, raw []byte, ext string) ([]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(z.File) > 8192 {
		return nil, ErrOffice
	}
	parts := make(map[int]*zip.File)
	var shared *zip.File
	var expanded uint64
	for _, file := range z.File {
		var number int
		switch ext {
		case ".docx":
			if file.Name == "word/document.xml" {
				number = 1
			}
		case ".pptx":
			number = officePartNumber(file.Name, "ppt/slides/slide")
		case ".xlsx":
			if file.Name == "xl/sharedStrings.xml" {
				shared = file
			}
			number = officePartNumber(file.Name, "xl/worksheets/sheet")
		}
		if number > 0 || file == shared {
			if file.UncompressedSize64 > 32<<20 || expanded+file.UncompressedSize64 > 64<<20 {
				return nil, ErrOffice
			}
			expanded += file.UncompressedSize64
		}
		if number > 0 {
			if parts[number] != nil {
				return nil, ErrOffice
			}
			parts[number] = file
		}
	}
	if len(parts) == 0 || len(parts) > 1024 {
		return nil, ErrOffice
	}
	order := make([]int, 0, len(parts))
	for n := range parts {
		order = append(order, n)
	}
	slices.Sort(order)
	var stringsTable []string
	if shared != nil {
		if err := officeXML(ctx, shared, func(d *xml.Decoder, start xml.StartElement) error {
			if start.Name.Local != "si" {
				return nil
			}
			if len(stringsTable) >= 250000 {
				return ErrOffice
			}
			var item cellText
			if err := d.DecodeElement(&item, &start); err != nil {
				return err
			}
			stringsTable = append(stringsTable, item.value())
			return nil
		}, nil); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	for _, n := range order {
		part := parts[n]
		first := true
		err := officeXML(ctx, part, func(d *xml.Decoder, start xml.StartElement) error {
			var value string
			if ext == ".xlsx" {
				switch start.Name.Local {
				case "row":
					for _, a := range start.Attr {
						if a.Name.Local == "hidden" && (a.Value == "true" || a.Value == "1") {
							return d.Skip()
						}
					}
				case "c":
					var cell sheetCell
					if err := d.DecodeElement(&cell, &start); err != nil {
						return err
					}
					text, err := cell.value(stringsTable)
					if err != nil {
						return err
					}
					if text != "" {
						value = cell.Reference + "=" + text + "\t"
					}
				}
			} else {
				switch start.Name.Local {
				case "t":
					if err := d.DecodeElement(&value, &start); err != nil {
						return err
					}
				case "br", "cr":
					value = "\n"
				case "tab":
					value = "\t"
				case "del":
					return d.Skip()
				}
			}
			if value != "" {
				if first && ext != ".docx" {
					fmt.Fprintf(&out, "\n[%s]\n", strings.TrimSuffix(path.Base(part.Name), ".xml"))
				}
				first = false
				if out.Len()+len(value) > MaxAttachment {
					return ErrOffice
				}
				out.WriteString(value)
			}
			return nil
		}, func(end xml.EndElement) {
			switch end.Name.Local {
			case "row", "p", "tr":
				out.WriteByte('\n')
			case "tc":
				out.WriteByte('\t')
			}
		})
		if err != nil {
			return nil, err
		}
	}
	text := bytes.TrimSpace(out.Bytes())
	if len(text) == 0 || len(text) > MaxAttachment {
		return nil, ErrOffice
	}
	return text, nil
}

func officePartNumber(name, prefix string) int {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".xml") {
		return 0
	}
	number, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".xml"))
	if err != nil {
		return 0
	}
	return number
}

func officeXML(ctx context.Context, file *zip.File, start func(*xml.Decoder, xml.StartElement) error, end func(xml.EndElement)) error {
	r, err := file.Open()
	if err != nil {
		return ErrOffice
	}
	defer r.Close()
	decoder := xml.NewDecoder(io.LimitReader(r, 32<<20+1))
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return ErrOffice
		}
		switch t := token.(type) {
		case xml.StartElement:
			if start(decoder, t) != nil {
				return ErrOffice
			}
		case xml.EndElement:
			if end != nil {
				end(t)
			}
		}
	}
}

type cellText struct {
	// Plain holds unformatted cell text.
	Plain string `xml:"t"`
	// Runs preserves each formatted fragment in order.
	Runs []string `xml:"r>t"`
}

func (t cellText) value() string { return t.Plain + strings.Join(t.Runs, "") }

type sheetCell struct {
	// Reference preserves sparse column and row coordinates.
	Reference string `xml:"r,attr"`
	// Type indicates shared, inline or cached cell data.
	Type string `xml:"t,attr"`
	// Cached holds the cell value or a shared string index.
	Cached string `xml:"v"`
	// Inline holds strings written directly into the worksheet.
	Inline cellText `xml:"is"`
}

func (c sheetCell) value(table []string) (string, error) {
	switch c.Type {
	case "s":
		i, err := strconv.Atoi(c.Cached)
		if err != nil || i < 0 || i >= len(table) {
			return "", ErrOffice
		}
		return table[i], nil
	case "inlineStr":
		return c.Inline.value(), nil
	default:
		return c.Cached, nil
	}
}
