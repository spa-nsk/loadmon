// Package helpcontent содержит встроенную справку по интерфейсу (Markdown
// рядом с кодом) и исходные статьи базы знаний для первичного наполнения БД.
// HTML здесь не хранится и не исполняется: Markdown преобразуется безопасным
// рендерером, который экранирует весь пользовательский текст.
package helpcontent

import (
	"embed"
	"html"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed docs/*.md kb/*.md
var files embed.FS

// Doc — статья справки по интерфейсу.
type Doc struct {
	Slug    string
	Title   string
	Route   string
	Routes  []string // дополнительные маршруты, для которых действует эта же статья
	Kind    string   // menu, page, card
	Summary string
	Order   int
	Updated string
	Body    string
	HTML    string
}

// KBSeed — исходная статья базы знаний для первого заполнения таблицы.
type KBSeed struct {
	Slug    string
	Title   string
	Summary string
	Goal    string
	Steps   string
	Result  string
	Notes   string
	Tags    string
	Order   int
}

var docs = loadDocs()

func loadDocs() []Doc {
	entries, err := files.ReadDir("docs")
	if err != nil {
		return nil
	}
	out := make([]Doc, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := files.ReadFile("docs/" + e.Name())
		if err != nil {
			continue
		}
		meta, body := parseFrontMatter(string(raw))
		slug := meta["slug"]
		if slug == "" {
			slug = strings.TrimSuffix(e.Name(), ".md")
		}
		title := meta["title"]
		if title == "" {
			title = slug
		}
		order, _ := strconv.Atoi(meta["order"])
		route := meta["route"]
		var routes []string
		if route != "" {
			routes = append(routes, route)
		}
		for _, r := range strings.FieldsFunc(meta["routes"], func(ch rune) bool { return ch == ',' || ch == ';' }) {
			r = strings.TrimSpace(r)
			if r != "" {
				routes = append(routes, r)
			}
		}
		if route == "" && len(routes) > 0 {
			route = routes[0]
		}
		out = append(out, Doc{
			Slug: slug, Title: title, Route: route, Routes: routes, Kind: meta["kind"],
			Summary: meta["summary"], Order: order, Updated: meta["updated"],
			Body: body, HTML: RenderMarkdown(body),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].Title < out[j].Title
	})
	return out
}

// Docs возвращает копию списка встроенных статей.
func Docs() []Doc {
	out := make([]Doc, len(docs))
	copy(out, docs)
	return out
}

// DocBySlug ищет встроенную статью по slug.
func DocBySlug(slug string) *Doc {
	for i := range docs {
		if docs[i].Slug == slug {
			d := docs[i]
			return &d
		}
	}
	return nil
}

// NormalizeRoute приводит путь к виду без query и завершающего слэша.
func NormalizeRoute(p string) string {
	p = strings.TrimSpace(p)
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	return p
}

// DocForRoute подбирает статью для текущего URL. Для карточек с :id и
// вложенными путями используется совпадение по префиксу.
func DocForRoute(route string) *Doc {
	p := NormalizeRoute(route)
	// Сначала точное совпадение: это важно для /help/request, /help/ui и
	// /admin/help, чтобы они не перехватывались общим /help или /admin.
	for i := range docs {
		candidates := docs[i].Routes
		if len(candidates) == 0 {
			candidates = []string{docs[i].Route}
		}
		for _, candidate := range candidates {
			if NormalizeRoute(candidate) == p {
				return &docs[i]
			}
		}
	}
	for i := range docs {
		candidates := docs[i].Routes
		if len(candidates) == 0 {
			candidates = []string{docs[i].Route}
		}
		for _, candidate := range candidates {
			r := NormalizeRoute(candidate)
			if r == "" || r == "/" {
				continue
			}
			if strings.HasPrefix(p, r+"/") {
				return &docs[i]
			}
		}
	}
	return nil
}

// KBSeeds загружает исходные статьи базы знаний из kb/*.md.
func KBSeeds() []KBSeed {
	entries, err := files.ReadDir("kb")
	if err != nil {
		return nil
	}
	var out []KBSeed
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := files.ReadFile("kb/" + e.Name())
		if err != nil {
			continue
		}
		meta, body := parseFrontMatter(string(raw))
		slug := meta["slug"]
		if slug == "" {
			slug = strings.TrimSuffix(e.Name(), ".md")
		}
		order, _ := strconv.Atoi(meta["order"])
		out = append(out, KBSeed{
			Slug: slug, Title: meta["title"], Summary: meta["summary"],
			Goal: meta["goal"], Steps: body, Result: meta["result"], Notes: meta["notes"],
			Tags: meta["tags"], Order: order,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].Title < out[j].Title
	})
	return out
}

func parseFrontMatter(s string) (map[string]string, string) {
	meta := map[string]string{}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return meta, strings.TrimSpace(s)
	}
	rest := s[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return meta, strings.TrimSpace(s)
	}
	head := rest[:end]
	body := strings.TrimSpace(rest[end+4:])
	for _, line := range strings.Split(head, "\n") {
		i := strings.Index(line, ":")
		if i < 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		val = strings.Trim(val, `"'`)
		if key != "" {
			meta[key] = val
		}
	}
	return meta, body
}

var tableSepRe = regexp.MustCompile(`^:?-{2,}:?$`)

func splitTableRow(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func isTableSep(s string) bool {
	parts := splitTableRow(s)
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		if !tableSepRe.MatchString(p) {
			return false
		}
	}
	return true
}

func isSpecialLine(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return true
	}
	if strings.HasPrefix(t, "#") || strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") ||
		strings.HasPrefix(t, "```") || strings.HasPrefix(t, "|") || strings.HasPrefix(t, ">") {
		return true
	}
	if _, _, ok := orderedItem(t); ok {
		return true
	}
	return false
}

func orderedItem(s string) (string, string, bool) {
	t := strings.TrimSpace(s)
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i == 0 || i+1 >= len(t) || t[i] != '.' || t[i+1] != ' ' {
		return "", "", false
	}
	return t[:i], strings.TrimSpace(t[i+2:]), true
}

// RenderMarkdown безопасно преобразует ограниченный Markdown в HTML. HTML в
// исходном тексте не исполняется: он экранируется. Поддерживаются заголовки,
// абзацы, списки, таблицы, блоки кода, **жирный**, *курсив*, `код` и ссылки.
func RenderMarkdown(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var b strings.Builder
	for i := 0; i < len(lines); {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			i++
			continue
		}
		if strings.HasPrefix(t, "```") {
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			b.WriteString("<pre><code>")
			b.WriteString(html.EscapeString(strings.Join(code, "\n")))
			b.WriteString("</code></pre>\n")
			continue
		}
		if strings.HasPrefix(t, "#") {
			level := 0
			for level < len(t) && level < 6 && t[level] == '#' {
				level++
			}
			if level > 0 && (level == len(t) || t[level] == ' ') {
				text := strings.TrimSpace(t[level:])
				b.WriteString("<h" + strconv.Itoa(level) + ">" + renderInline(text) + "</h" + strconv.Itoa(level) + ">\n")
				i++
				continue
			}
		}
		if strings.HasPrefix(t, "|") && i+1 < len(lines) && isTableSep(strings.TrimSpace(lines[i+1])) {
			head := splitTableRow(t)
			b.WriteString("<div class=\"table-responsive\"><table class=\"table table-sm table-bordered align-middle\"><thead><tr>")
			for _, h := range head {
				b.WriteString("<th>" + renderInline(h) + "</th>")
			}
			b.WriteString("</tr></thead><tbody>")
			i += 2
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				row := splitTableRow(lines[i])
				b.WriteString("<tr>")
				for _, c := range row {
					b.WriteString("<td>" + renderInline(c) + "</td>")
				}
				b.WriteString("</tr>")
				i++
			}
			b.WriteString("</tbody></table></div>\n")
			continue
		}
		if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
			b.WriteString("<ul>")
			for i < len(lines) && (strings.HasPrefix(strings.TrimSpace(lines[i]), "- ") || strings.HasPrefix(strings.TrimSpace(lines[i]), "* ")) {
				item := strings.TrimSpace(lines[i])[2:]
				b.WriteString("<li>" + renderInline(item) + "</li>")
				i++
			}
			b.WriteString("</ul>\n")
			continue
		}
		if _, _, ok := orderedItem(t); ok {
			b.WriteString("<ol>")
			for i < len(lines) {
				_, item, ok := orderedItem(strings.TrimSpace(lines[i]))
				if !ok {
					break
				}
				b.WriteString("<li>" + renderInline(item) + "</li>")
				i++
			}
			b.WriteString("</ol>\n")
			continue
		}
		if strings.HasPrefix(t, ">") {
			var quoted []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				quoted = append(quoted, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
				i++
			}
			b.WriteString("<blockquote>" + RenderMarkdown(strings.Join(quoted, "\n")) + "</blockquote>\n")
			continue
		}
		var para []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" && !isSpecialLine(lines[i]) {
			para = append(para, strings.TrimSpace(lines[i]))
			i++
		}
		if len(para) > 0 {
			b.WriteString("<p>" + renderInline(strings.Join(para, " ")) + "</p>\n")
		} else {
			b.WriteString("<p>" + renderInline(t) + "</p>\n")
			i++
		}
	}
	return b.String()
}

func renderInline(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '`' {
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				b.WriteString("<code>" + html.EscapeString(s[i+1:i+1+j]) + "</code>")
				i += j + 2
				continue
			}
		}
		if strings.HasPrefix(s[i:], "**") {
			if j := strings.Index(s[i+2:], "**"); j >= 0 {
				b.WriteString("<strong>" + renderInline(s[i+2:i+2+j]) + "</strong>")
				i += j + 4
				continue
			}
		}
		if s[i] == '*' {
			if j := strings.IndexByte(s[i+1:], '*'); j >= 0 {
				b.WriteString("<em>" + renderInline(s[i+1:i+1+j]) + "</em>")
				i += j + 2
				continue
			}
		}
		if s[i] == '[' {
			if close := strings.Index(s[i:], "]("); close > 0 {
				start := i + close + 2
				if end := strings.IndexByte(s[start:], ')'); end >= 0 {
					label := s[i+1 : i+close]
					href := s[start : start+end]
					if safe := safeHref(href); safe != "" {
						b.WriteString("<a href=\"" + html.EscapeString(safe) + "\" target=\"_blank\" rel=\"noopener\">" + renderInline(label) + "</a>")
					} else {
						b.WriteString(html.EscapeString(label))
					}
					i = start + end + 1
					continue
				}
			}
		}
		// Важно декодировать руну, а не байт: иначе кириллица в UTF-8
		// превращается в последовательность латинских символов («Ð...»).
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteString(html.EscapeString(string(r)))
		i += size
	}
	return b.String()
}

func safeHref(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	switch strings.ToLower(u.Scheme) {
	case "":
		if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "#") {
			return raw
		}
		return ""
	case "http", "https", "mailto":
		return raw
	default:
		return ""
	}
}

// RouteFromURL extracts a normalized route from an absolute URL or path; it is
// used when a request comes from a page that stores location.href.
func RouteFromURL(raw string) string {
	if raw == "" {
		return "/"
	}
	if u, err := url.Parse(raw); err == nil && u.Path != "" {
		return NormalizeRoute(u.Path)
	}
	return NormalizeRoute(raw)
}

// MakeSlug делает безопасный slug из заголовка (для формы статьи).
func MakeSlug(title string) string {
	title = strings.ToLower(strings.TrimSpace(title))
	var b strings.Builder
	lastDash := false
	for _, r := range title {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		case r >= 'а' && r <= 'я':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "article"
	}
	return path.Base(s)
}
