package readme

import (
	"net/url"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

func ExtractURLs(data []byte) []string {
	markdown := goldmark.New(goldmark.WithExtensions(extension.Linkify))
	document := markdown.Parser().Parse(text.NewReader(data))

	var urls []string
	seen := make(map[string]bool)
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		var address string
		switch link := node.(type) {
		case *ast.Link:
			address = string(link.Destination)
		case *ast.AutoLink:
			address = string(link.URL(data))
		default:
			return ast.WalkContinue, nil
		}

		if seen[address] {
			return ast.WalkContinue, nil
		}

		parsed, err := url.Parse(address)
		if err == nil && parsed.Hostname() != "" && (parsed.Scheme == "http" || parsed.Scheme == "https") {
			urls = append(urls, address)
			seen[address] = true
		}

		return ast.WalkContinue, nil
	})

	return urls
}
