package github

import (
	"bytes"
	"io"
	"strings"

	"github.com/code-golf/code-golf/config"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/vinovest/sqlx"
	treeblood "github.com/wyatt915/goldmark-treeblood"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// TODO Make our own minimal wiki that doesn't use GitHub. Reward contrib.
func Wiki(db *sqlx.DB) error {
	fs := memfs.New()

	if _, err := git.Clone(memory.NewStorage(), fs, &git.CloneOptions{
		Depth: 1,
		URL:   "https://github.com/code-golf/code-golf.wiki",
	}); err != nil {
		return err
	}

	files, err := fs.ReadDir("/")
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("TRUNCATE wiki"); err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO wiki VALUES ($1, $2, $3, $4, $5)")
	if err != nil {
		return err
	}

	markdown := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)

	// V2 converts LaTeX math to MathML to avoid client side MathJax.
	markdownV2 := goldmark.New(
		goldmark.WithExtensions(extension.GFM, treeblood.MathML()),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)

	for _, file := range files {
		name := strings.TrimSuffix(file.Name(), ".md")
		slug := config.ID(name)
		section := ""

		switch name {
		case "Home":
			slug = ""
		case "Constraint-Specifications", "Hole-Specific-Tips", "Other-Sites",
			"Spigot-Algorithms", "Tutorial", "Useful-Links":
			name = strings.ReplaceAll(name, "-", " ")
		default:
			if lang, ok := config.AllLangByID[slug]; ok {
				name = lang.Name
				slug = "langs/" + slug
				section = "Languages"
			} else {
				continue
			}
		}

		f, err := fs.Open(file.Name())
		if err != nil {
			return err
		}

		md, err := io.ReadAll(f)
		if err != nil {
			return err
		}

		var html bytes.Buffer
		if err := markdown.Convert(md, &html); err != nil {
			return err
		}

		var htmlV2 bytes.Buffer
		if err := markdownV2.Convert(md, &htmlV2); err != nil {
			return err
		}

		if _, err := stmt.Exec(
			slug, section, name, html.String(), htmlV2.String(),
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}
