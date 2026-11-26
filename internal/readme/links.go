package readme

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

func ExtractURLs(data []byte) []string {
	markdown := goldmark.New(goldmark.WithExtensions(extension.Linkify))
	document := markdown.Parser().Parse(text.NewReader(data))

	var urls []string
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch link := node.(type) {
		case *ast.Link:
			urls = append(urls, string(link.Destination))
		case *ast.AutoLink:
			urls = append(urls, string(link.URL(data)))
		}

		return ast.WalkContinue, nil
	})

	return urls
}
