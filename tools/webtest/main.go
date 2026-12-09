// Команда webtest — функциональный смоук-тест запущенного server_web_new:
// проверяет вход, доступ без сессии, отдачу ключевых страниц и наличие в них
// данных, а также кнопку «Визуализация» в карточке конфигурации сервера.
//
// Рассчитан на тестовый стенд из deploy/test (PostgreSQL + tools/testseed):
//
//	LOADMON_CONFIG=... go run ./tools/testseed -reset
//	cd server_web_new && LOADMON_CONFIG=... ../.dsh-tools/bin/server_web_new
//	go run ./tools/webtest -base http://127.0.0.1:9001
//
// Код возврата 1, если хотя бы одна проверка не прошла.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"
)

type check struct {
	name     string
	path     string
	wantCode int
	contains []string
	// forbidden — подстроки, которых быть не должно (ошибки beego, паника)
	forbidden []string
}

var errMarkers = []string{
	"beego application error",
	"can't find templatefile",
	"runtime error",
}

var failures int

func main() {
	base := flag.String("base", "http://127.0.0.1:9001", "базовый URL запущенного server_web_new")
	email := flag.String("email", "admin@test.local", "логин тестового пользователя")
	password := flag.String("password", "admin", "пароль тестового пользователя")
	viewerEmail := flag.String("viewer-email", "viewer@test.local", "логин пользователя без прав администратора")
	viewerPassword := flag.String("viewer-password", "viewer", "пароль пользователя без прав администратора")
	flag.Parse()

	anon := newClient()
	auth := newClient()

	fmt.Printf("Стенд: %s\n\n", *base)

	// 1. Без сессии защищённая страница должна отправлять на вход.
	expectStatus("анонимный доступ", anon, *base+"/sprsrv/hwconflist/0", http.StatusFound)

	// 2. Вход.
	if !login(auth, *base, *email, *password) {
		fmt.Printf("FAIL  вход: не удалось авторизоваться (%s)\n", *email)
		os.Exit(1)
	}
	fmt.Printf("PASS  вход: %s\n", *email)

	// 3. Страницы, которые читают данные из БД (не требуют metrics_grpc).
	checks := []check{
		{name: "список серверов", path: "/sprsrv/hwconflist/0", wantCode: 200,
			contains: []string{"CZ2001A01", "ProLiant DL380 Gen10"}},
		{name: "справочник площадок", path: "/sprsrv/datacentersitelist/0", wantCode: 200,
			contains: []string{"ЦОД «Север»", "DC-NORTH"}},
		{name: "справочник СХД", path: "/sprsrv/storagesystemslist/0", wantCode: 200,
			contains: []string{"DORADO-01", "UNITY-01"}},
		{name: "карточка сервера", path: "/sprsrv/hwconfedit-tab/1", wantCode: 200,
			contains: []string{"Прошивка BIOS/ROM", "Визуализация", `href="/sprsrv/hwconfvisual/1"`}},
		{name: "3D-вид сервера", path: "/sprsrv/hwconfvisual/1", wantCode: 200,
			contains: []string{"HCV_DATA", "server3d.js"}},
		{name: "журнал действий", path: "/admin/userlog", wantCode: 200,
			contains: []string{"Журнал"}},
		{name: "статика CSS", path: "/static/css/loadmon.css", wantCode: 200,
			contains: []string{".spr-classic-table"}},
	}
	for _, c := range checks {
		runCheck(auth, *base, c)
	}

	// 4. Несуществующий маршрут — честный 404, а не страница ошибки шаблона.
	expectStatus("неизвестный маршрут", auth, *base+"/no-such-page", http.StatusNotFound)

	// 5. Права: наблюдатель видит справочники, но не админские журналы.
	viewer := newClient()
	if !login(viewer, *base, *viewerEmail, *viewerPassword) {
		fail("вход наблюдателя", fmt.Sprintf("не удалось авторизоваться (%s)", *viewerEmail))
	} else {
		fmt.Printf("PASS  вход: %s\n", *viewerEmail)
		expectStatus("наблюдатель: админка недоступна", viewer, *base+"/admin/userlog", http.StatusFound)
		expectStatus("наблюдатель: справочник доступен", viewer, *base+"/sprsrv/hwconflist/0", http.StatusOK)
	}

	fmt.Println()
	if failures > 0 {
		fmt.Printf("ИТОГО: %d проверок не прошло\n", failures)
		os.Exit(1)
	}
	fmt.Println("ИТОГО: все проверки прошли")
}

func newClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Jar:     jar,
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // редиректы проверяем явно
		},
	}
}

func login(c *http.Client, base, email, password string) bool {
	form := url.Values{"email": {email}, "password": {password}}
	resp, err := c.PostForm(base+"/user/login/sprsrv_view2_all_0", form)
	if err != nil {
		fmt.Printf("FAIL  вход: %v\n", err)
		return false
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusFound {
		return false
	}
	return strings.Contains(resp.Header.Get("Location"), "/sprsrv/")
}

func expectStatus(name string, c *http.Client, target string, want int) {
	resp, err := c.Get(target)
	if err != nil {
		fail(name, fmt.Sprintf("запрос не выполнен: %v", err))
		return
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != want {
		fail(name, fmt.Sprintf("код %d, ожидался %d", resp.StatusCode, want))
		return
	}
	fmt.Printf("PASS  %s (код %d)\n", name, resp.StatusCode)
}

func runCheck(c *http.Client, base string, ch check) {
	resp, err := c.Get(base + ch.path)
	if err != nil {
		fail(ch.name, fmt.Sprintf("запрос не выполнен: %v", err))
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fail(ch.name, fmt.Sprintf("чтение ответа: %v", err))
		return
	}
	text := string(body)
	if resp.StatusCode != ch.wantCode {
		fail(ch.name, fmt.Sprintf("%s: код %d, ожидался %d", ch.path, resp.StatusCode, ch.wantCode))
		return
	}
	for _, f := range append(errMarkers, ch.forbidden...) {
		if strings.Contains(text, f) {
			fail(ch.name, fmt.Sprintf("%s: в ответе найдено %q", ch.path, f))
			return
		}
	}
	for _, want := range ch.contains {
		if !strings.Contains(text, want) {
			fail(ch.name, fmt.Sprintf("%s: нет ожидаемого %q", ch.path, want))
			return
		}
	}
	fmt.Printf("PASS  %s (%s, %d байт)\n", ch.name, ch.path, len(body))
}

func fail(name, reason string) {
	failures++
	fmt.Printf("FAIL  %s: %s\n", name, reason)
}
