package models

import "time"

// HelpArticle — статья базы знаний (сценарий «желаемый результат → как
// достичь через интерфейс»). Администраторы создают и редактируют статьи в
// /admin/help; интерфейсная справка по страницам/карточкам хранится рядом с
// кодом (пакет helpcontent).
type HelpArticle struct {
	Id          int64     `form:"Id" orm:"auto;pk;column(id)"`
	Title       string    `form:"Title" orm:"column(title);size(512)"`
	Slug        string    `form:"Slug" orm:"column(slug);size(255);unique"`
	Summary     string    `form:"Summary" orm:"column(summary);size(2048)"`
	Goal        string    `form:"Goal" orm:"column(goal);type(text)"`
	Steps       string    `form:"Steps" orm:"column(steps);type(text)"`
	Result      string    `form:"Result" orm:"column(result);type(text)"`
	Notes       string    `form:"Notes" orm:"column(notes);type(text)"`
	Tags        string    `form:"Tags" orm:"column(tags);size(512)"`
	Status      string    `form:"Status" orm:"column(status);size(32)"` // draft / published / archived
	AuthorId    int64     `form:"AuthorId" orm:"column(author_id)"`
	AuthorName  string    `form:"AuthorName" orm:"column(author_name);size(255)"`
	CreatedAt   time.Time `form:"CreatedAt" orm:"column(created_at);type(datetime)"`
	UpdatedAt   time.Time `form:"UpdatedAt" orm:"column(updated_at);type(datetime)"`
	PublishedAt time.Time `form:"PublishedAt" orm:"column(published_at);null;type(datetime)"`
}

func (m *HelpArticle) TableName() string { return "help_articles" }

func (m *HelpArticle) TableIndex() [][]string {
	return [][]string{{"Status"}, {"Tags"}}
}

const (
	HelpStatusDraft     = "draft"
	HelpStatusPublished = "published"
	HelpStatusArchived  = "archived"
)

// HelpRequest — запрос пользователя на дополнение базы знаний.
type HelpRequest struct {
	Id         int64     `form:"Id" orm:"auto;pk;column(id)"`
	UserId     int64     `form:"UserId" orm:"column(user_id)"`
	UserName   string    `form:"UserName" orm:"column(user_name);size(255)"`
	Route      string    `form:"Route" orm:"column(route);size(512)"`
	PageTitle  string    `form:"PageTitle" orm:"column(page_title);size(512)"`
	Title      string    `form:"Title" orm:"column(title);size(512)"`
	Goal       string    `form:"Goal" orm:"column(goal);type(text)"`
	Details    string    `form:"Details" orm:"column(details);type(text)"`
	Steps      string    `form:"Steps" orm:"column(steps);type(text)"`
	Status     string    `form:"Status" orm:"column(status);size(32)"`
	Priority   int       `form:"Priority" orm:"column(priority)"`
	AssigneeId int64     `form:"AssigneeId" orm:"column(assignee_id)"`
	ArticleId  int64     `form:"ArticleId" orm:"column(article_id)"`
	CreatedAt  time.Time `form:"CreatedAt" orm:"column(created_at);type(datetime)"`
	UpdatedAt  time.Time `form:"UpdatedAt" orm:"column(updated_at);type(datetime)"`
	ClosedAt   time.Time `form:"ClosedAt" orm:"column(closed_at);null;type(datetime)"`
}

func (m *HelpRequest) TableName() string { return "help_requests" }

func (m *HelpRequest) TableIndex() [][]string {
	return [][]string{{"Status"}, {"UserId"}, {"CreatedAt"}}
}

const (
	HelpRequestNew        = "new"
	HelpRequestReview     = "review"
	HelpRequestAccepted   = "accepted"
	HelpRequestInProgress = "in_progress"
	HelpRequestPublished  = "published"
	HelpRequestRejected   = "rejected"
)

// HelpRequestComment — комментарий к запросу (пользователь или администратор).
type HelpRequestComment struct {
	Id        int64     `form:"Id" orm:"auto;pk;column(id)"`
	RequestId int64     `form:"RequestId" orm:"column(request_id);index"`
	UserId    int64     `form:"UserId" orm:"column(user_id)"`
	Author    string    `form:"Author" orm:"column(author);size(255)"`
	IsAdmin   bool      `form:"IsAdmin" orm:"column(is_admin)"`
	Body      string    `form:"Body" orm:"column(body);type(text)"`
	CreatedAt time.Time `form:"CreatedAt" orm:"column(created_at);type(datetime)"`
}

func (m *HelpRequestComment) TableName() string { return "help_request_comments" }

// HelpAttachment — вложение к статье базы знаний или к запросу. Файл лежит в
// ./uploads/help, в БД — только безопасное сгенерированное имя.
type HelpAttachment struct {
	Id           int64     `form:"Id" orm:"auto;pk;column(id)"`
	OwnerType    string    `form:"OwnerType" orm:"column(owner_type);size(16)"` // article / request
	OwnerId      int64     `form:"OwnerId" orm:"column(owner_id)"`
	OriginalName string    `form:"OriginalName" orm:"column(original_name);size(512)"`
	StoredName   string    `form:"StoredName" orm:"column(stored_name);size(255)"`
	ContentType  string    `form:"ContentType" orm:"column(content_type);size(255)"`
	SizeBytes    int64     `form:"SizeBytes" orm:"column(size_bytes)"`
	Caption      string    `form:"Caption" orm:"column(caption);size(1024)"`
	UserId       int64     `form:"UserId" orm:"column(user_id)"`
	CreatedAt    time.Time `form:"CreatedAt" orm:"column(created_at);type(datetime)"`
}

func (m *HelpAttachment) TableName() string { return "help_attachments" }

func (m *HelpAttachment) TableIndex() [][]string {
	return [][]string{{"OwnerType", "OwnerId"}}
}

// HelpArticleFeedback — обратная связь по статье базы знаний.
type HelpArticleFeedback struct {
	Id        int64     `form:"Id" orm:"auto;pk;column(id)"`
	ArticleId int64     `form:"ArticleId" orm:"column(article_id);index"`
	UserId    int64     `form:"UserId" orm:"column(user_id)"`
	Helpful   bool      `form:"Helpful" orm:"column(helpful)"`
	Comment   string    `form:"Comment" orm:"column(comment);size(2048)"`
	CreatedAt time.Time `form:"CreatedAt" orm:"column(created_at);type(datetime)"`
}

func (m *HelpArticleFeedback) TableName() string { return "help_article_feedback" }
