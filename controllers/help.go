package controllers

import (
	"fmt"
	"html/template"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"

	"loadmon/helpcontent"
	"loadmon/models"
)

const helpUploadDir = "./uploads/help"

var helpSeedOnce sync.Once

type helpDocView struct {
	helpcontent.Doc
	HTML template.HTML
}

type helpKBView struct {
	models.HelpArticle
	GoalHTML    template.HTML
	StepsHTML   template.HTML
	ResultHTML  template.HTML
	NotesHTML   template.HTML
	TagList     []string
	Attachments []models.HelpAttachment
	Helpful     int64
	NotHelpful  int64
}

type helpRequestView struct {
	models.HelpRequest
	StatusLabel string
	StatusClass string
	Comments    []models.HelpRequestComment
	Attachments []models.HelpAttachment
	CanManage   bool
}

func helpSessionUser(this *MainController) (int64, string, int) {
	sess := this.GetSession("loadmon")
	if sess == nil {
		return 0, "", 0
	}
	m := sess.(models.LoadFilter).Map
	id, _ := m["user_id"].(int64)
	first, _ := m["first"].(string)
	last, _ := m["last"].(string)
	priv, _ := m["privilage"].(int)
	name := strings.TrimSpace(first + " " + last)
	if name == "" {
		name, _ = m["username"].(string)
	}
	return id, name, priv
}

func helpUserLabel(id int64, name string) string {
	if strings.TrimSpace(name) != "" {
		return name
	}
	return fmt.Sprintf("Пользователь #%d", id)
}

func helpStatusLabel(s string) string {
	switch s {
	case models.HelpRequestNew:
		return "Новый"
	case models.HelpRequestReview:
		return "На рассмотрении"
	case models.HelpRequestAccepted:
		return "Принят"
	case models.HelpRequestInProgress:
		return "В работе"
	case models.HelpStatusPublished: // совпадает с HelpRequestPublished ("published")
		return "Опубликовано"
	case models.HelpRequestRejected:
		return "Отклонён"
	case models.HelpStatusDraft:
		return "Черновик"
	case models.HelpStatusArchived:
		return "Архив"
	}
	return s
}

func helpStatusClass(s string) string {
	switch s {
	case models.HelpRequestNew:
		return "text-bg-secondary"
	case models.HelpRequestReview:
		return "text-bg-info"
	case models.HelpRequestAccepted:
		return "text-bg-primary"
	case models.HelpRequestInProgress:
		return "text-bg-warning"
	case models.HelpRequestPublished:
		return "text-bg-success"
	case models.HelpRequestRejected:
		return "text-bg-danger"
	}
	return "text-bg-secondary"
}

func ensureHelpSeeds(o orm.Ormer) {
	helpSeedOnce.Do(func() {
		now := time.Now().Local()
		for _, seed := range helpcontent.KBSeeds() {
			if seed.Title == "" {
				continue
			}
			slug := seed.Slug
			if slug == "" {
				slug = helpcontent.MakeSlug(seed.Title)
			}
			// Добавляем только отсутствующие статьи: новые стартовые сценарии
			// появляются после обновления, а отредактированные администратором
			// статьи не перезаписываются.
			n, err := o.QueryTable(new(models.HelpArticle)).Filter("Slug", slug).Count()
			if err != nil || n > 0 {
				continue
			}
			a := &models.HelpArticle{
				Title: seed.Title, Slug: slug, Summary: seed.Summary,
				Goal: seed.Goal, Steps: seed.Steps, Result: seed.Result, Notes: seed.Notes,
				Tags: seed.Tags, Status: models.HelpStatusPublished,
				AuthorName: "Система", CreatedAt: now, UpdatedAt: now, PublishedAt: now,
			}
			_, _ = o.Insert(a)
		}
	})
}

func helpKBViewFrom(o orm.Ormer, a *models.HelpArticle, withAttachments bool) helpKBView {
	v := helpKBView{
		HelpArticle: *a,
		GoalHTML:    template.HTML(helpcontent.RenderMarkdown(a.Goal)),
		StepsHTML:   template.HTML(helpcontent.RenderMarkdown(a.Steps)),
		ResultHTML:  template.HTML(helpcontent.RenderMarkdown(a.Result)),
		NotesHTML:   template.HTML(helpcontent.RenderMarkdown(a.Notes)),
		TagList:     splitHelpTags(a.Tags),
	}
	if withAttachments {
		_, _ = o.QueryTable(new(models.HelpAttachment)).
			Filter("OwnerType", "article").Filter("OwnerId", a.Id).OrderBy("Id").All(&v.Attachments)
	}
	if n, err := o.QueryTable(new(models.HelpArticleFeedback)).Filter("ArticleId", a.Id).Filter("Helpful", true).Count(); err == nil {
		v.Helpful = n
	}
	if n, err := o.QueryTable(new(models.HelpArticleFeedback)).Filter("ArticleId", a.Id).Filter("Helpful", false).Count(); err == nil {
		v.NotHelpful = n
	}
	return v
}

func splitHelpTags(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func helpRequestViewFrom(o orm.Ormer, r *models.HelpRequest, userID int64, isAdmin bool) helpRequestView {
	v := helpRequestView{
		HelpRequest: *r, StatusLabel: helpStatusLabel(r.Status), StatusClass: helpStatusClass(r.Status),
		CanManage: isAdmin,
	}
	_, _ = o.QueryTable(new(models.HelpRequestComment)).Filter("RequestId", r.Id).OrderBy("Id").All(&v.Comments)
	_, _ = o.QueryTable(new(models.HelpAttachment)).Filter("OwnerType", "request").Filter("OwnerId", r.Id).OrderBy("Id").All(&v.Attachments)
	if isAdmin || r.UserId == userID {
		v.CanManage = true
	}
	return v
}

func helpDocSearch(q string) []helpDocView {
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]helpDocView, 0)
	for _, d := range helpcontent.Docs() {
		if q == "" || strings.Contains(strings.ToLower(d.Title+" "+d.Summary+" "+d.Body), q) {
			out = append(out, helpDocView{Doc: d, HTML: template.HTML(d.HTML)})
		}
	}
	return out
}

// helpDocForRoute подбирает встроенную справку по маршруту страницы. Для
// страниц самой справки/админки справки возвращает обзорную статью "/" (как
// и ссылки «Справка по этой странице» на этих страницах, см. HelpIndex).
func helpDocForRoute(route string) *helpcontent.Doc {
	route = strings.TrimSpace(route)
	if strings.HasPrefix(route, "/help") || strings.HasPrefix(route, "/admin/help") {
		route = "/"
	}
	return helpcontent.DocForRoute(helpcontent.RouteFromURL(route))
}

func helpPublishedArticles(o orm.Ormer, q string) []helpKBView {
	q = strings.ToLower(strings.TrimSpace(q))
	var rows []models.HelpArticle
	_, _ = o.QueryTable(new(models.HelpArticle)).Filter("Status", models.HelpStatusPublished).OrderBy("-UpdatedAt", "Id").All(&rows)
	out := make([]helpKBView, 0, len(rows))
	for i := range rows {
		a := rows[i]
		if q != "" {
			hay := strings.ToLower(a.Title + " " + a.Summary + " " + a.Goal + " " + a.Steps + " " + a.Result + " " + a.Notes + " " + a.Tags)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, helpKBViewFrom(o, &a, false))
	}
	return out
}

// HelpIndex — центр справки: вкладки «Интерфейс», «База знаний», «Мои запросы».
func (this *MainController) HelpIndex() {
	this.activeContent("help/index")
	RegisterRequest(this, LogTypeViewLoadTable)
	o := orm.NewOrm()
	ensureHelpSeeds(o)

	tab := this.GetString("tab")
	if tab == "" {
		tab = "ui"
	}
	switch tab {
	case "ui", "kb", "requests":
	default:
		tab = "ui"
	}
	q := strings.TrimSpace(this.GetString("q"))
	uid, uname, priv := helpSessionUser(this)
	_ = uname
	this.Data["HelpTab"] = tab
	this.Data["HelpQuery"] = q
	this.Data["HelpDocs"] = helpDocSearch(q)
	this.Data["KBArticles"] = helpPublishedArticles(o, q)
	this.Data["HelpDocMissing"] = false
	this.Data["IsHelpAdmin"] = priv == 3

	if tab == "ui" {
		route := strings.TrimSpace(this.GetString("route"))
		slug := strings.TrimSpace(this.GetString("slug"))
		var doc *helpcontent.Doc
		if slug != "" {
			doc = helpcontent.DocBySlug(slug)
		} else if route != "" {
			doc = helpDocForRoute(route)
			if doc == nil {
				this.Data["HelpDocMissing"] = true
			}
		}
		if doc == nil && route == "" && slug == "" {
			doc = helpcontent.DocBySlug("main-menu")
		}
		if doc != nil {
			this.Data["HelpDoc"] = helpDocView{Doc: *doc, HTML: template.HTML(doc.HTML)}
		}
	}

	if tab == "requests" {
		if uid > 0 {
			var rows []models.HelpRequest
			_, _ = o.QueryTable(new(models.HelpRequest)).Filter("UserId", uid).OrderBy("-CreatedAt").All(&rows)
			views := make([]helpRequestView, 0, len(rows))
			for i := range rows {
				views = append(views, helpRequestViewFrom(o, &rows[i], uid, priv == 3))
			}
			this.Data["MyRequests"] = views
		}
	}
}

// HelpPanel — JSON для всплывающей справки по иконке «?» на текущей странице.
// Форма при этом не перезагружается: JS открывает модальное окно и по закрытию
// возвращает пользователя в то же состояние формы (фильтры, прокрутка, карта).
//
// Маршрут: GET /help/panel?route=<текущий путь>
func (this *MainController) HelpPanel() {
	route := strings.TrimSpace(this.GetString("route"))
	normalized := helpcontent.NormalizeRoute(helpcontent.RouteFromURL(route))
	doc := helpDocForRoute(route)
	if doc == nil {
		this.Data["json"] = map[string]interface{}{
			"found": false,
			"route": normalized,
		}
		this.ServeJSON()
		return
	}
	this.Data["json"] = map[string]interface{}{
		"found":   true,
		"slug":    doc.Slug,
		"title":   doc.Title,
		"summary": doc.Summary,
		"updated": doc.Updated,
		"html":    doc.HTML,
		"route":   normalized,
	}
	this.ServeJSON()
}

// HelpArticle — просмотр опубликованной статьи базы знаний.
func (this *MainController) HelpArticle() {
	slug := strings.TrimSpace(this.Ctx.Input.Param(":slug"))
	this.activeContent("help/article")
	RegisterRequest(this, LogTypeViewLoadTable)
	o := orm.NewOrm()
	ensureHelpSeeds(o)
	var a models.HelpArticle
	if err := o.QueryTable(new(models.HelpArticle)).Filter("Slug", slug).One(&a); err != nil {
		flash := beego.NewFlash()
		flash.Error("Статья базы знаний не найдена.")
		flash.Store(&this.Controller)
		this.Redirect("/help?tab=kb", 302)
		return
	}
	_, _, priv := helpSessionUser(this)
	if a.Status != models.HelpStatusPublished && priv != 3 {
		flash := beego.NewFlash()
		flash.Error("Статья ещё не опубликована.")
		flash.Store(&this.Controller)
		this.Redirect("/help?tab=kb", 302)
		return
	}
	v := helpKBViewFrom(o, &a, true)
	this.Data["Article"] = v
	// Дополнительно: обернуть HTML-поля в template.HTML (помощник уже это делает).
	this.Data["ArticleStatusLabel"] = helpStatusLabel(a.Status)
}

// HelpArticleFeedback — обратная связь по статье.
func (this *MainController) HelpArticleFeedback() {
	slug := strings.TrimSpace(this.Ctx.Input.Param(":slug"))
	o := orm.NewOrm()
	var a models.HelpArticle
	if err := o.QueryTable(new(models.HelpArticle)).Filter("Slug", slug).One(&a); err != nil {
		this.Abort("404")
		return
	}
	uid, uname, _ := helpSessionUser(this)
	fb := &models.HelpArticleFeedback{
		ArticleId: a.Id, UserId: uid,
		Helpful:   strings.TrimSpace(this.GetString("helpful")) == "1",
		Comment:   strings.TrimSpace(this.GetString("comment")),
		CreatedAt: time.Now().Local(),
	}
	_ = uname
	if _, err := o.Insert(fb); err == nil {
		flash := beego.NewFlash()
		flash.Notice("Спасибо за обратную связь.")
		flash.Store(&this.Controller)
	}
	this.Redirect("/help/article/"+a.Slug+"#feedback", 302)
}

// HelpRequestCreate — форма и создание запроса на дополнение.
func (this *MainController) HelpRequestCreate() {
	this.activeContent("help/request_form")
	o := orm.NewOrm()
	uid, uname, _ := helpSessionUser(this)
	route := strings.TrimSpace(this.GetString("route"))
	pageTitle := strings.TrimSpace(this.GetString("page_title"))
	if route == "" {
		route = this.GetString("page")
	}
	if pageTitle == "" {
		if d := helpcontent.DocForRoute(helpcontent.RouteFromURL(route)); d != nil {
			pageTitle = d.Title
		}
	}
	if route != "" && !strings.HasPrefix(route, "/") {
		route = "/" + route
	}
	if this.Ctx.Input.Method() == "POST" {
		title := strings.TrimSpace(this.GetString("title"))
		goal := strings.TrimSpace(this.GetString("goal"))
		details := strings.TrimSpace(this.GetString("details"))
		steps := strings.TrimSpace(this.GetString("steps"))
		if title == "" {
			title = pageTitle
		}
		if title == "" {
			title = "Дополнение к справке"
		}
		if goal == "" {
			flash := beego.NewFlash()
			flash.Error("Опишите желаемый результат — это обязательное поле.")
			flash.Store(&this.Controller)
			this.Data["FormTitle"] = title
			this.Data["FormGoal"] = goal
			this.Data["FormDetails"] = details
			this.Data["FormSteps"] = steps
			this.Data["FormRoute"] = route
			this.Data["FormPageTitle"] = pageTitle
			return
		}
		now := time.Now().Local()
		req := &models.HelpRequest{
			UserId: uid, UserName: helpUserLabel(uid, uname), Route: route, PageTitle: pageTitle,
			Title: title, Goal: goal, Details: details, Steps: steps,
			Status: models.HelpRequestNew, Priority: 2, CreatedAt: now, UpdatedAt: now,
		}
		if _, err := o.Insert(req); err != nil {
			flash := beego.NewFlash()
			flash.Error("Не удалось сохранить запрос: %v", err)
			flash.Store(&this.Controller)
			return
		}
		this.helpSaveUploads("Attachments", "request", req.Id, uid)
		flash := beego.NewFlash()
		flash.Notice("Запрос №%d создан. Администратор увидит его в очереди.", req.Id)
		flash.Store(&this.Controller)
		this.Redirect("/help/request/"+strconv.FormatInt(req.Id, 10), 302)
		return
	}
	this.Data["FormRoute"] = route
	this.Data["FormPageTitle"] = pageTitle
}

// HelpRequests — короткий редирект на вкладку «Мои запросы».
func (this *MainController) HelpRequests() {
	this.Redirect("/help?tab=requests", 302)
}

// HelpRequestView — детальная страница запроса для автора и администратора.
func (this *MainController) HelpRequestView() {
	this.activeContent("help/request_view")
	id, _ := strconv.ParseInt(this.Ctx.Input.Param(":id"), 10, 64)
	o := orm.NewOrm()
	var r models.HelpRequest
	if err := o.QueryTable(new(models.HelpRequest)).Filter("Id", id).One(&r); err != nil {
		this.Abort("404")
		return
	}
	uid, uname, priv := helpSessionUser(this)
	isAdmin := priv == 3
	if !isAdmin && r.UserId != uid {
		this.Abort("403")
		return
	}
	if this.Ctx.Input.Method() == "POST" {
		body := strings.TrimSpace(this.GetString("comment"))
		if body != "" {
			_, _ = o.Insert(&models.HelpRequestComment{
				RequestId: r.Id, UserId: uid, Author: helpUserLabel(uid, uname), IsAdmin: isAdmin,
				Body: body, CreatedAt: time.Now().Local(),
			})
		}
		// Владелец запроса может приложить скриншот/файл.
		this.helpSaveUploads("Attachments", "request", r.Id, uid)
		r.UpdatedAt = time.Now().Local()
		_, _ = o.Update(&r, "UpdatedAt")
		this.Redirect("/help/request/"+strconv.FormatInt(r.Id, 10), 302)
		return
	}
	this.Data["Request"] = helpRequestViewFrom(o, &r, uid, isAdmin)
}

// HelpAttachmentDownload — выдача вложения только авторизованным пользователям.
func (this *MainController) HelpAttachmentDownload() {
	id, _ := strconv.ParseInt(this.Ctx.Input.Param(":id"), 10, 64)
	o := orm.NewOrm()
	var a models.HelpAttachment
	if err := o.QueryTable(new(models.HelpAttachment)).Filter("Id", id).One(&a); err != nil {
		this.Abort("404")
		return
	}
	_, _, priv := helpSessionUser(this)
	uid, _, _ := helpSessionUser(this)
	if a.OwnerType == "request" {
		var r models.HelpRequest
		if err := o.QueryTable(new(models.HelpRequest)).Filter("Id", a.OwnerId).One(&r); err != nil {
			this.Abort("404")
			return
		}
		if priv != 3 && r.UserId != uid {
			this.Abort("403")
			return
		}
	} else if a.OwnerType == "article" {
		var art models.HelpArticle
		if err := o.QueryTable(new(models.HelpArticle)).Filter("Id", a.OwnerId).One(&art); err != nil {
			this.Abort("404")
			return
		}
		if art.Status != models.HelpStatusPublished && priv != 3 {
			this.Abort("403")
			return
		}
	}
	name := filepath.Base(a.StoredName)
	if name == "" || strings.Contains(name, "..") {
		this.Abort("404")
		return
	}
	full := filepath.Join(helpUploadDir, name)
	if _, err := os.Stat(full); err != nil {
		this.Abort("404")
		return
	}
	if a.ContentType != "" {
		this.Ctx.Output.Header("Content-Type", a.ContentType)
	}
	this.Ctx.Output.Header("Content-Disposition", fmt.Sprintf("inline; filename=%q", a.OriginalName))
	this.Ctx.Output.Header("X-Content-Type-Options", "nosniff")
	http.ServeFile(this.Ctx.ResponseWriter, this.Ctx.Request, full)
}

func (this *MainController) helpSaveUploads(field, ownerType string, ownerID, userID int64) []models.HelpAttachment {
	if this.Ctx.Request.MultipartForm == nil {
		_ = this.Ctx.Request.ParseMultipartForm(32 << 20)
	}
	if this.Ctx.Request.MultipartForm == nil {
		return nil
	}
	fhs := this.Ctx.Request.MultipartForm.File[field]
	if len(fhs) == 0 {
		return nil
	}
	if err := os.MkdirAll(helpUploadDir, 0755); err != nil {
		return nil
	}
	o := orm.NewOrm()
	var out []models.HelpAttachment
	for _, fh := range fhs {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".pdf":
		default:
			continue
		}
		if fh.Size <= 0 || fh.Size > 10<<20 {
			continue
		}
		src, err := fh.Open()
		if err != nil {
			continue
		}
		stored := fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeHelpFileName(filepath.Base(fh.Filename)))
		dstPath := filepath.Join(helpUploadDir, stored)
		dst, err := os.Create(dstPath)
		if err != nil {
			src.Close()
			continue
		}
		_, copyErr := io.Copy(dst, src)
		_ = dst.Close()
		_ = src.Close()
		if copyErr != nil {
			_ = os.Remove(dstPath)
			continue
		}
		ct := mime.TypeByExtension(ext)
		if ct == "" {
			ct = "application/octet-stream"
		}
		a := models.HelpAttachment{
			OwnerType: ownerType, OwnerId: ownerID,
			OriginalName: filepath.Base(fh.Filename), StoredName: stored,
			ContentType: ct, SizeBytes: fh.Size,
			UserId: userID, CreatedAt: time.Now().Local(),
		}
		if _, err := o.Insert(&a); err == nil {
			out = append(out, a)
		}
	}
	return out
}

func sanitizeHelpFileName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "file"
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		case r >= 'а' && r <= 'я', r >= 'А' && r <= 'Я':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._")
	if out == "" {
		return "file"
	}
	return out
}

// ---------- Администрирование базы знаний ----------

// AdminHelpIndex — список статей и очередь запросов.
func (this *MainController) AdminHelpIndex() {
	if !this.RequireAdmin() {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}
	this.activeContent("admin/help")
	RegisterRequest(this, LogTypeAdminAction)
	o := orm.NewOrm()
	ensureHelpSeeds(o)
	tab := this.GetString("tab")
	if tab != "requests" {
		tab = "articles"
	}
	q := strings.TrimSpace(this.GetString("q"))
	this.Data["HelpAdminTab"] = tab
	this.Data["HelpQuery"] = q

	var articles []models.HelpArticle
	_, _ = o.QueryTable(new(models.HelpArticle)).OrderBy("-UpdatedAt", "Id").All(&articles)
	if q != "" {
		ql := strings.ToLower(q)
		filtered := articles[:0]
		for _, a := range articles {
			if strings.Contains(strings.ToLower(a.Title+" "+a.Summary+" "+a.Tags+" "+a.Status), ql) {
				filtered = append(filtered, a)
			}
		}
		articles = filtered
	}
	view := make([]struct {
		models.HelpArticle
		StatusLabel string
		StatusClass string
	}, 0, len(articles))
	for _, a := range articles {
		view = append(view, struct {
			models.HelpArticle
			StatusLabel string
			StatusClass string
		}{HelpArticle: a, StatusLabel: helpStatusLabel(a.Status), StatusClass: helpStatusClass(a.Status)})
	}
	this.Data["AdminArticles"] = view

	status := strings.TrimSpace(this.GetString("status"))
	var requests []models.HelpRequest
	_, _ = o.QueryTable(new(models.HelpRequest)).OrderBy("-CreatedAt", "Id").All(&requests)
	rviews := make([]helpRequestView, 0, len(requests))
	for i := range requests {
		r := requests[i]
		if status != "" && r.Status != status {
			continue
		}
		if q != "" {
			ql := strings.ToLower(q)
			if !strings.Contains(strings.ToLower(r.Title+" "+r.Goal+" "+r.Details+" "+r.UserName+" "+r.Route+" "+r.Status), ql) {
				continue
			}
		}
		rviews = append(rviews, helpRequestViewFrom(o, &r, 0, true))
	}
	this.Data["AdminRequests"] = rviews
	this.Data["RequestStatusFilter"] = status
	this.Data["RequestStatuses"] = []struct{ Value, Label string }{
		{"", "Все"}, {models.HelpRequestNew, "Новый"}, {models.HelpRequestReview, "На рассмотрении"},
		{models.HelpRequestAccepted, "Принят"}, {models.HelpRequestInProgress, "В работе"},
		{models.HelpRequestPublished, "Опубликовано"}, {models.HelpRequestRejected, "Отклонён"},
	}
}

// AdminHelpArticleEdit — создание/редактирование статьи базы знаний.
func (this *MainController) AdminHelpArticleEdit() {
	if !this.RequireAdmin() {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}
	this.activeContent("admin/helparticle")
	o := orm.NewOrm()
	ensureHelpSeeds(o)
	idStr := this.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	uid, uname, _ := helpSessionUser(this)
	article := models.HelpArticle{}
	if id > 0 {
		if err := o.QueryTable(new(models.HelpArticle)).Filter("Id", id).One(&article); err != nil {
			this.Abort("404")
			return
		}
	} else {
		article.Status = models.HelpStatusDraft
	}
	this.Data["ArticleStatuses"] = []struct{ Value, Label string }{
		{models.HelpStatusDraft, "Черновик"}, {models.HelpStatusPublished, "Опубликовано"}, {models.HelpStatusArchived, "Архив"},
	}
	if this.Ctx.Input.Method() == "POST" {
		article.Title = strings.TrimSpace(this.GetString("Title"))
		article.Summary = strings.TrimSpace(this.GetString("Summary"))
		article.Goal = strings.TrimSpace(this.GetString("Goal"))
		article.Steps = strings.TrimSpace(this.GetString("Steps"))
		article.Result = strings.TrimSpace(this.GetString("Result"))
		article.Notes = strings.TrimSpace(this.GetString("Notes"))
		article.Tags = strings.TrimSpace(this.GetString("Tags"))
		if article.Title == "" {
			flash := beego.NewFlash()
			flash.Error("Заголовок статьи обязателен.")
			flash.Store(&this.Controller)
			this.Data["ArticleEdit"] = article
			return
		}
		status := strings.TrimSpace(this.GetString("Status"))
		switch status {
		case models.HelpStatusDraft, models.HelpStatusPublished, models.HelpStatusArchived:
		default:
			status = models.HelpStatusDraft
		}
		now := time.Now().Local()
		article.Status = status
		if article.Slug == "" || strings.TrimSpace(this.GetString("Slug")) != "" {
			article.Slug = helpcontent.MakeSlug(this.GetString("Slug"))
			if article.Slug == "article" {
				article.Slug = helpcontent.MakeSlug(article.Title)
			}
		}
		if status == models.HelpStatusPublished && article.PublishedAt.IsZero() {
			article.PublishedAt = now
		}
		article.AuthorId, article.AuthorName = uid, helpUserLabel(uid, uname)
		article.UpdatedAt = now
		if article.Id == 0 {
			article.CreatedAt = now
			if _, err := o.Insert(&article); err != nil {
				flash := beego.NewFlash()
				flash.Error("Не удалось сохранить статью: %v", err)
				flash.Store(&this.Controller)
				this.Data["ArticleEdit"] = article
				return
			}
		} else {
			if _, err := o.Update(&article); err != nil {
				flash := beego.NewFlash()
				flash.Error("Не удалось сохранить статью: %v", err)
				flash.Store(&this.Controller)
				this.Data["ArticleEdit"] = article
				return
			}
		}
		if this.GetString("DeleteAttachment") != "" {
			aid, _ := strconv.ParseInt(this.GetString("DeleteAttachment"), 10, 64)
			this.deleteHelpAttachment(aid)
		}
		this.helpSaveUploads("Attachments", "article", article.Id, uid)
		flash := beego.NewFlash()
		flash.Notice("Статья сохранена.")
		flash.Store(&this.Controller)
		this.Redirect("/admin/help/article/"+strconv.FormatInt(article.Id, 10), 302)
		return
	}
	this.Data["ArticleEdit"] = article
	if article.Id > 0 {
		var atts []models.HelpAttachment
		_, _ = o.QueryTable(new(models.HelpAttachment)).Filter("OwnerType", "article").Filter("OwnerId", article.Id).OrderBy("Id").All(&atts)
		this.Data["ArticleAttachments"] = atts
	}
	this.Data["ArticlePreview"] = helpKBViewFrom(o, &article, false)
}

func (this *MainController) deleteHelpAttachment(id int64) {
	if id <= 0 {
		return
	}
	o := orm.NewOrm()
	var a models.HelpAttachment
	if err := o.QueryTable(new(models.HelpAttachment)).Filter("Id", id).One(&a); err != nil {
		return
	}
	_, _ = o.Delete(&a)
	_ = os.Remove(filepath.Join(helpUploadDir, filepath.Base(a.StoredName)))
}

// AdminHelpRequestView — управление запросом: статус, комментарии, создание статьи.
func (this *MainController) AdminHelpRequestView() {
	if !this.RequireAdmin() {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}
	this.activeContent("admin/helprequest")
	id, _ := strconv.ParseInt(this.Ctx.Input.Param(":id"), 10, 64)
	o := orm.NewOrm()
	var r models.HelpRequest
	if err := o.QueryTable(new(models.HelpRequest)).Filter("Id", id).One(&r); err != nil {
		this.Abort("404")
		return
	}
	uid, uname, _ := helpSessionUser(this)
	if this.Ctx.Input.Method() == "POST" {
		action := this.GetString("action")
		switch action {
		case "comment":
			body := strings.TrimSpace(this.GetString("comment"))
			if body != "" {
				_, _ = o.Insert(&models.HelpRequestComment{
					RequestId: r.Id, UserId: uid, Author: helpUserLabel(uid, uname), IsAdmin: true,
					Body: body, CreatedAt: time.Now().Local(),
				})
			}
		case "status":
			st := strings.TrimSpace(this.GetString("status"))
			switch st {
			case models.HelpRequestNew, models.HelpRequestReview, models.HelpRequestAccepted,
				models.HelpRequestInProgress, models.HelpRequestPublished, models.HelpRequestRejected:
				r.Status = st
				if st == models.HelpRequestPublished || st == models.HelpRequestRejected {
					r.ClosedAt = time.Now().Local()
				}
			}
			r.AssigneeId = uid
		case "create_article":
			now := time.Now().Local()
			slug := helpcontent.MakeSlug(r.Title)
			if slug == "article" {
				slug = fmt.Sprintf("request-%d", r.Id)
			}
			// Уникальность slug: добавляем номер запроса при совпадении.
			var cnt int64
			_, _ = o.QueryTable(new(models.HelpArticle)).Filter("Slug", slug).Count()
			if cnt > 0 {
				slug = fmt.Sprintf("%s-%d", slug, r.Id)
			}
			a := &models.HelpArticle{
				Title: r.Title, Slug: slug, Summary: r.Goal, Goal: r.Goal,
				Steps: r.Steps, Status: models.HelpStatusDraft,
				Tags: "", AuthorId: uid, AuthorName: helpUserLabel(uid, uname),
				CreatedAt: now, UpdatedAt: now,
			}
			if _, err := o.Insert(a); err == nil {
				r.ArticleId = a.Id
				r.Status = models.HelpRequestInProgress
				_, _ = o.Update(&r, "ArticleId", "Status", "UpdatedAt")
				this.Redirect("/admin/help/article/"+strconv.FormatInt(a.Id, 10), 302)
				return
			}
		}
		this.helpSaveUploads("Attachments", "request", r.Id, uid)
		r.UpdatedAt = time.Now().Local()
		if action == "status" {
			_, _ = o.Update(&r, "Status", "ClosedAt", "AssigneeId", "UpdatedAt")
		} else {
			_, _ = o.Update(&r, "UpdatedAt")
		}
		this.Redirect("/admin/help/request/"+strconv.FormatInt(r.Id, 10), 302)
		return
	}
	this.Data["Request"] = helpRequestViewFrom(o, &r, uid, true)
	this.Data["RequestStatuses"] = []struct{ Value, Label string }{
		{models.HelpRequestNew, "Новый"}, {models.HelpRequestReview, "На рассмотрении"},
		{models.HelpRequestAccepted, "Принят"}, {models.HelpRequestInProgress, "В работе"},
		{models.HelpRequestPublished, "Опубликовано"}, {models.HelpRequestRejected, "Отклонён"},
	}
}

// AdminHelpAttachmentDelete — удаление вложения статьи администратором.
func (this *MainController) AdminHelpAttachmentDelete() {
	if !this.RequireAdmin() {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}
	id, _ := strconv.ParseInt(this.Ctx.Input.Param(":id"), 10, 64)
	this.deleteHelpAttachment(id)
	flash := beego.NewFlash()
	flash.Notice("Вложение удалено.")
	flash.Store(&this.Controller)
	ref := this.GetString("return")
	if ref == "" {
		ref = "/admin/help"
	}
	this.Redirect(ref, 302)
}
