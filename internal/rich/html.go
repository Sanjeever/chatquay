package rich

import (
	"errors"
	"golang.org/x/net/html"
	"strings"
)

// HTMLText extracts inert readable text. No external references are resolved.
func HTMLText(source string) (string, error) {
	root, err := html.Parse(strings.NewReader(source))
	if err != nil {
		return "", errors.New("invalid HTML")
	}
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && (n.Data == "main" || n.Data == "article") {
			root = n
			break
		}
	}
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.TextNode {
			if v := strings.TrimSpace(n.Data); v != "" {
				b.WriteString(v)
				b.WriteByte(' ')
			}
			return
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "noscript", "style", "nav", "footer", "head", "svg", "form", "iframe", "template", "object", "canvas":
				return
			case "p", "li", "br", "div", "h1", "h2", "h3", "tr":
				b.WriteByte('\n')
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(root)
	return strings.TrimSpace(b.String()), nil
}
