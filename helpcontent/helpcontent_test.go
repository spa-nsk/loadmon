package helpcontent

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRenderMarkdownSafetyAndTable(t *testing.T) {
	md := "## Поля\n\n| Поле | Значение |\n|---|---|\n| `Name` | Имя <b> |\n\n- один\n- два\n\n[ссылка](/sprsrv/view2) [плохая](javascript:alert(1))"
	out := RenderMarkdown(md)
	if !strings.Contains(out, "<table") || !strings.Contains(out, "<code>Name</code>") {
		t.Fatalf("таблица/код не отрендерены: %s", out)
	}
	if strings.Contains(out, "javascript:") || strings.Contains(out, "<b>") {
		t.Fatalf("в HTML попал небезопасный ввод: %s", out)
	}
	if !strings.Contains(out, `href="/sprsrv/view2"`) || !strings.Contains(out, "<ul>") {
		t.Fatalf("ссылка/список не отрендерены: %s", out)
	}
	if !strings.Contains(out, "Поля") || !strings.Contains(out, "Имя") {
		t.Fatalf("кириллица повреждена при рендере: %s", out)
	}
}

func TestDocsCoverage(t *testing.T) {
	need := []string{
		"/", "/sprsrv/view2", "/sprsrv/updatebase-tab", "/sprsrv/vmperfday",
		"/sprsrv/vmperfperiod", "/sprsrv/hwconfedit-tab", "/sprsrv/zabbixperfperiod",
		"/sprsrv/datacentersitemap", "/sprsrv/utilization3d", "/sprsrv/utilizationitsystems",
		"/sprsrv/vm", "/sprsrv/cluster", "/sprsrv/clusterperfperiod",
		"/sprsrv/hostperfperiod", "/sprsrv/storagesystemconfigview",
		"/sprsrv/equipmentplacement", "/sprsrv/hwviewlist", "/sprsrv/storagesystemslist",
		"/sprsrv/datacentersiteview", "/sprsrv/utilization", "/sprsrv/utildatacenter",
		"/sprsrv/clusterperfday", "/sprsrv/hostperfday", "/sprsrv/storagesystemmetricsview",
	}
	for _, r := range need {
		if DocForRoute(r) == nil {
			t.Errorf("нет встроенной справки для %s", r)
		}
	}
	if DocForRoute("/sprsrv/view2/all/0") == nil {
		t.Error("не сработал префиксный матч для /sprsrv/view2/all/0")
	}
	if DocForRoute("/sprsrv/unknown") != nil {
		t.Error("неизвестный маршрут не должен находить справку")
	}
}

func TestKBSeedsPresent(t *testing.T) {
	seeds := KBSeeds()
	if len(seeds) < 21 {
		t.Fatalf("стартовых статей базы знаний=%d, ожидали не менее 21", len(seeds))
	}
	foundServerSearch := false
	for _, seed := range seeds {
		if seed.Slug == "search-itsystems-by-servers" && seed.Title == "Поиск ИТ систем по списку серверов" {
			foundServerSearch = true
		}
	}
	if !foundServerSearch {
		t.Fatal("нет стартовой статьи «Поиск ИТ систем по списку серверов»")
	}
	for _, s := range seeds {
		if s.Slug == "" || s.Title == "" || s.Goal == "" || s.Steps == "" {
			t.Fatalf("неполная стартовая статья: %+v", s)
		}
	}
}

func TestAllMenuRoutesCovered(t *testing.T) {
	raw, err := os.ReadFile("../server_web_new/views/header.tpl")
	if err != nil {
		t.Skipf("header.tpl недоступен: %v", err)
	}
	re := regexp.MustCompile(`href="(/[^"#]+)"`)
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		h := strings.SplitN(m[1], "?", 2)[0]
		if strings.HasPrefix(h, "/static") || strings.HasPrefix(h, "/user") || h == "/" {
			continue
		}
		h = strings.ReplaceAll(h, "{{$m.Name}}", "")
		if h == "" || seen[h] {
			continue
		}
		seen[h] = true
		doc := DocForRoute(h)
		if doc == nil {
			t.Errorf("пункт меню %s не покрыт справкой", h)
			continue
		}
		// Для каждого меню должна быть отдельная карточка с основным route,
		// а не общая статья-пакет с несколькими routes.
		primary := NormalizeRoute(doc.Route)
		p := NormalizeRoute(h)
		if primary != "/" && p != primary && !strings.HasPrefix(p, primary+"/") {
			t.Errorf("пункт меню %s использует пакетную/чужую справку: slug=%s route=%s", h, doc.Slug, doc.Route)
		}
	}
}

func TestDirectoryDocsDescribeContextMenu(t *testing.T) {
	need := []string{
		"view2", "clusterlist", "vm-list", "hwconflist", "networklist", "datacentersitelist",
		"networkequipmentlist", "rackcabinetlist", "storagevolumeslist", "hwviewlist",
		"bladesystemslist", "clustersprlist", "networkequipmenttypelist", "tapelibrarieslist",
		"storagesystemslist", "ipaddresslist", "admin-localities", "admin-deactivatedservers",
	}
	for _, slug := range need {
		d := DocBySlug(slug)
		if d == nil {
			t.Errorf("нет статьи %s", slug)
			continue
		}
		if !strings.Contains(d.Body, "## Правая кнопка мыши") {
			t.Errorf("в статье %s нет раздела о правой кнопке мыши", slug)
		}
	}
}

func TestContextMenuTargetsCovered(t *testing.T) {
	files, err := filepath.Glob("../server_web_new/views/sprsrv/*.tpl")
	if err != nil {
		t.Fatal(err)
	}
	adminFiles, _ := filepath.Glob("../server_web_new/views/admin/*.tpl")
	files = append(files, adminFiles...)
	hrefRe := regexp.MustCompile(`class="ctx-menu-item[^"]*"\s+href="([^"]+)"`)
	tplRe := regexp.MustCompile(`\{\{.*?\}\}`)
	checked := map[string]bool{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range hrefRe.FindAllStringSubmatch(string(raw), -1) {
			h := m[1]
			if strings.HasPrefix(h, "#") {
				continue
			}
			if i := strings.IndexAny(h, `'"`); i >= 0 {
				h = h[:i]
			}
			h = tplRe.ReplaceAllString(h, "1")
			h = strings.SplitN(h, "?", 2)[0]
			if !strings.HasPrefix(h, "/") || checked[h] {
				continue
			}
			checked[h] = true
			if DocForRoute(h) == nil {
				t.Errorf("цель контекстного меню %s (%s) не покрыта справкой", h, filepath.Base(f))
			}
		}
	}
}
