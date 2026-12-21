package bcn

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Text is the norm's text alone, one line per block, without BCN's notes. Every part arrives as an
// HTML fragment in Content.
func (d *NormDocument) Text() (string, error) {
	var raw strings.Builder
	if err := writeText(&raw, d.Content); err != nil {
		return "", err
	}

	var text strings.Builder
	blank := false
	for line := range strings.SplitSeq(raw.String(), "\n") {
		// Fields also takes the non-breaking spaces BCN indents with.
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			blank = text.Len() > 0
			continue
		}
		if blank {
			text.WriteByte('\n')
			blank = false
		}
		text.WriteString(line)
		text.WriteByte('\n')
	}
	return text.String(), nil
}

func writeText(out *strings.Builder, parts []ContentNode) error {
	for _, part := range parts {
		fragment, err := html.Parse(strings.NewReader(part.HTML))
		if err != nil {
			return err
		}
		writeNode(out, fragment)
		out.WriteByte('\n')
		if err := writeText(out, part.Children); err != nil {
			return err
		}
	}
	return nil
}

func writeNode(out *strings.Builder, node *html.Node) {
	if isNote(node) {
		return
	}
	if node.Type == html.TextNode {
		out.WriteString(strings.ReplaceAll(node.Data, "\n", " "))
		return
	}

	block := node.Type == html.ElementNode && slices.Contains([]string{"div", "p", "br", "tr", "li", "table"}, node.Data)
	if block {
		out.WriteByte('\n')
	}
	for child := range node.ChildNodes() {
		writeNode(out, child)
	}
	if block && node.Data != "br" {
		out.WriteByte('\n')
	}
}

// isNote reports BCN's notes: the amending reference beside a sentence (class "n"), the marker of a
// footnote (class "n rnp") and the footnote itself (class "np").
func isNote(node *html.Node) bool {
	for _, attr := range node.Attr {
		if attr.Key == "class" {
			classes := strings.Fields(attr.Val)
			return slices.Contains(classes, "n") || slices.Contains(classes, "np")
		}
	}
	return false
}
