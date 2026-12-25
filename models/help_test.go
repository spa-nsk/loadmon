package models

import "testing"

func TestHelpTables(t *testing.T) {
	cases := []struct {
		model interface{ TableName() string }
		want  string
	}{
		{&HelpArticle{}, "help_articles"},
		{&HelpRequest{}, "help_requests"},
		{&HelpRequestComment{}, "help_request_comments"},
		{&HelpAttachment{}, "help_attachments"},
		{&HelpArticleFeedback{}, "help_article_feedback"},
	}
	for _, c := range cases {
		if got := c.model.TableName(); got != c.want {
			t.Errorf("TableName=%q, ожидали %q", got, c.want)
		}
	}
}
