// Package docs embeds the repository's living design documents for the Admin Docs Viewer.
package docs

import (
	"embed"
	"fmt"
	"html"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

//go:embed README.md architecture/*.md database/*.md screens/*.md api/*.md
var embeddedFS embed.FS

// Entry describes one embedded design document in navigation.
type Entry struct {
	Category string `json:"category"`
	Path     string `json:"path"`
	Title    string `json:"title"`
}

// View holds a rendered design document for the Admin Docs Viewer.
type View struct {
	Category string `json:"category"`
	Path     string `json:"path"`
	Title    string `json:"title"`
	HTML     string `json:"html"`
}

var categoryOrder = []struct {
	dir   string
	label string
}{
	{"architecture", "Architecture"},
	{"database", "Database"},
	{"screens", "Screens"},
	{"api", "API"},
}

// List returns all embedded design documents grouped by category.
func List() ([]Entry, error) {
	entries := []Entry{{Category: "Overview", Path: "README.md", Title: "Design Docs Index"}}
	for _, cat := range categoryOrder {
		matches, err := fs.Glob(embeddedFS, cat.dir+"/*.md")
		if err != nil {
			return nil, fmt.Errorf("glob %s: %w", cat.dir, err)
		}
		for _, p := range matches {
			entries = append(entries, Entry{
				Category: cat.label,
				Path:     p,
				Title:    extractTitle(p),
			})
		}
	}
	return entries, nil
}

// Render reads an embedded markdown document by relative path and converts it to safe HTML.
func Render(relPath string) (View, error) {
	if relPath == "" {
		relPath = "README.md"
	}
	if strings.Contains(relPath, "..") || strings.HasPrefix(relPath, "/") {
		return View{}, fs.ErrNotExist
	}
	clean := path.Clean(relPath)
	raw, err := fs.ReadFile(embeddedFS, clean)
	if err != nil {
		return View{}, err
	}

	cat := "Overview"
	for _, c := range categoryOrder {
		if strings.HasPrefix(clean, c.dir+"/") {
			cat = c.label
			break
		}
	}

	return View{
		Category: cat,
		Path:     clean,
		Title:    extractTitleFromContent(string(raw), clean),
		HTML:     markdownToHTML(string(raw)),
	}, nil
}

func extractTitle(p string) string {
	raw, err := fs.ReadFile(embeddedFS, p)
	if err != nil {
		return p
	}
	return extractTitleFromContent(string(raw), p)
}

func extractTitleFromContent(md, fallback string) string {
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return fallback
}

var (
	reCodeInline = regexp.MustCompile("`([^`]+)`")
	reBold       = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reLink       = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
)

func formatInline(s string) string {
	escaped := html.EscapeString(s)
	escaped = reCodeInline.ReplaceAllString(escaped, `<code class="rounded bg-sand/60 px-1 py-0.5 font-mono text-xs">$1</code>`)
	escaped = reBold.ReplaceAllString(escaped, `<strong class="font-semibold text-ink">$1</strong>`)
	escaped = reLink.ReplaceAllStringFunc(escaped, func(m string) string {
		parts := reLink.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		href := parts[2]
		if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
			return fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer" class="text-pine underline decoration-sand underline-offset-2">%s</a>`, href, parts[1])
		}
		return parts[1]
	})
	return escaped
}

func markdownToHTML(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out strings.Builder
	inCode := false
	inList := false
	inTable := false

	closeList := func() {
		if inList {
			out.WriteString("</ul>\n")
			inList = false
		}
	}
	closeTable := func() {
		if inTable {
			out.WriteString("</tbody></table></div>\n")
			inTable = false
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			closeList()
			closeTable()
			if !inCode {
				inCode = true
				out.WriteString(`<pre class="my-3 overflow-x-auto rounded border border-sand bg-paper p-3 font-mono text-xs text-ink"><code>`)
			} else {
				inCode = false
				out.WriteString("</code></pre>\n")
			}
			continue
		}
		if inCode {
			out.WriteString(html.EscapeString(line) + "\n")
			continue
		}

		if trimmed == "" {
			closeList()
			closeTable()
			continue
		}

		if trimmed == "---" {
			closeList()
			closeTable()
			out.WriteString(`<hr class="my-5 border-sand" />` + "\n")
			continue
		}

		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			closeList()
			cells := splitTableRow(trimmed)
			if isSeparatorRow(cells) {
				continue
			}
			if !inTable {
				inTable = true
				out.WriteString(`<div class="my-3 overflow-x-auto rounded border border-sand"><table class="w-full text-left text-xs"><thead class="border-b border-sand bg-paper font-medium text-ink/80"><tr>`)
				for _, c := range cells {
					out.WriteString(`<th class="px-3 py-2">` + formatInline(c) + `</th>`)
				}
				out.WriteString(`</tr></thead><tbody class="divide-y divide-sand/60 bg-white">`)
			} else {
				out.WriteString("<tr>")
				for _, c := range cells {
					out.WriteString(`<td class="px-3 py-2">` + formatInline(c) + `</td>`)
				}
				out.WriteString("</tr>")
			}
			continue
		}
		closeTable()

		switch {
		case strings.HasPrefix(trimmed, "### "):
			closeList()
			out.WriteString(`<h3 class="mt-5 mb-2 font-serif text-base font-semibold text-pine">` + formatInline(strings.TrimPrefix(trimmed, "### ")) + "</h3>\n")
		case strings.HasPrefix(trimmed, "## "):
			closeList()
			out.WriteString(`<h2 class="mt-6 mb-2 border-b border-sand pb-1 font-serif text-lg font-semibold text-pine">` + formatInline(strings.TrimPrefix(trimmed, "## ")) + "</h2>\n")
		case strings.HasPrefix(trimmed, "# "):
			closeList()
			out.WriteString(`<h1 class="mb-3 font-serif text-2xl font-semibold text-pine">` + formatInline(strings.TrimPrefix(trimmed, "# ")) + "</h1>\n")
		case strings.HasPrefix(trimmed, "> "):
			closeList()
			out.WriteString(`<blockquote class="my-3 border-l-2 border-vermillion pl-3 text-sm text-ink/80">` + formatInline(strings.TrimPrefix(trimmed, "> ")) + "</blockquote>\n")
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
			if !inList {
				inList = true
				out.WriteString(`<ul class="my-2 list-disc space-y-1 pl-5 text-sm text-ink/85">` + "\n")
			}
			out.WriteString("<li>" + formatInline(trimmed[2:]) + "</li>\n")
		default:
			closeList()
			out.WriteString(`<p class="my-2 text-sm leading-relaxed text-ink/85">` + formatInline(trimmed) + "</p>\n")
		}
	}
	closeList()
	closeTable()
	if inCode {
		out.WriteString("</code></pre>\n")
	}
	return out.String()
}

func splitTableRow(row string) []string {
	inner := strings.Trim(row, "|")
	parts := strings.Split(inner, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func isSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		cleaned := strings.Trim(c, ":- ")
		if cleaned != "" {
			return false
		}
	}
	return true
}
