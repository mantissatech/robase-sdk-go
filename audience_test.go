package robase

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

// recorder keeps each request and answers with one body.
type recorder struct {
	calls  []string
	bodies []map[string]any
	answer string
}

func (rec *recorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec.calls = append(rec.calls, r.Method+" "+r.URL.RequestURI())
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	rec.bodies = append(rec.bodies, body)
	w.Write([]byte(rec.answer))
}

func (rec *recorder) check(t *testing.T, want ...string) {
	t.Helper()
	if len(rec.calls) != len(want) {
		t.Fatalf("calls %v, want %v", rec.calls, want)
	}
	for i := range want {
		if rec.calls[i] != want[i] {
			t.Errorf("call %d: got %q, want %q", i, rec.calls[i], want[i])
		}
	}
}

func TestTemplates(t *testing.T) {
	rec := &recorder{answer: `{"object":"template","id":"tpl_1","name":"Receipt","alias":null,"status":"draft","published_at":null}`}
	c := newTestClient(t, rec)
	ctx := context.Background()

	id, err := c.Templates.Create(ctx, TemplateParams{Name: "Receipt", Alias: "receipt", Subject: "Order {{{ORDER}}}",
		HTML: "<p>{{{ORDER}}}</p>", Variables: []TemplateVariable{{Key: "ORDER", Type: "string"}}})
	if err != nil || id != "tpl_1" {
		t.Fatalf("Create: %q %v", id, err)
	}
	if rec.bodies[0]["alias"] != "receipt" || rec.bodies[0]["from"] != nil {
		t.Errorf("create body %v", rec.bodies[0])
	}
	got, err := c.Templates.Get(ctx, "my alias")
	if err != nil || got.Name != "Receipt" || got.Alias != "" || got.PublishedAt != nil {
		t.Fatalf("Get: %+v %v", got, err)
	}
	if err := c.Templates.Update(ctx, "tpl_1", TemplateParams{Subject: "New"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Templates.Publish(ctx, "tpl_1"); err != nil {
		t.Fatal(err)
	}
	if copyID, err := c.Templates.Duplicate(ctx, "tpl_1"); err != nil || copyID != "tpl_1" {
		t.Fatalf("Duplicate: %q %v", copyID, err)
	}
	if err := c.Templates.Delete(ctx, "tpl_1"); err != nil {
		t.Fatal(err)
	}
	rec.answer = `{"object":"list","has_more":true,"data":[{"id":"tpl_1"}]}`
	page, err := c.Templates.List(ctx, PageParams{Limit: 5, After: "tpl_0"})
	if err != nil || !page.HasMore || len(page.Data) != 1 {
		t.Fatalf("List: %+v %v", page, err)
	}
	rec.check(t, "POST /v1/templates", "GET /v1/templates/my%20alias", "PATCH /v1/templates/tpl_1",
		"POST /v1/templates/tpl_1/publish", "POST /v1/templates/tpl_1/duplicate", "DELETE /v1/templates/tpl_1",
		"GET /v1/templates?after=tpl_0&limit=5")
}

func TestSendWithTemplate(t *testing.T) {
	rec := &recorder{answer: `{"id":"em_1"}`}
	c := newTestClient(t, rec)
	_, err := c.Emails.Send(context.Background(), SendEmailParams{To: []string{"ada@example.com"},
		Template: &EmailTemplateRef{ID: "receipt", Variables: map[string]any{"ORDER": "A-1"}}})
	if err != nil {
		t.Fatal(err)
	}
	body := rec.bodies[0]
	// An empty sender or subject must not hide the template values.
	if _, ok := body["from"]; ok {
		t.Error("empty from was sent")
	}
	if _, ok := body["subject"]; ok {
		t.Error("empty subject was sent")
	}
	tpl, _ := body["template"].(map[string]any)
	if tpl["id"] != "receipt" || tpl["variables"].(map[string]any)["ORDER"] != "A-1" {
		t.Errorf("template %v", tpl)
	}
}

func TestContactsAndSegments(t *testing.T) {
	rec := &recorder{answer: `{"object":"contact","id":"con_1","email":"ada@example.com","first_name":null,"unsubscribed":true,"properties":{"plan":"pro"}}`}
	c := newTestClient(t, rec)
	ctx := context.Background()

	id, err := c.Contacts.Create(ctx, ContactParams{Email: "ada@example.com", FirstName: "Ada",
		Properties: map[string]any{"plan": "pro"}, Segments: []SegmentRef{{ID: "seg_1"}}})
	if err != nil || id != "con_1" {
		t.Fatalf("Create: %q %v", id, err)
	}
	if _, ok := rec.bodies[0]["unsubscribed"]; ok {
		t.Error("unset unsubscribed was sent")
	}
	got, err := c.Contacts.Get(ctx, "ada@example.com")
	if err != nil || !got.Unsubscribed || got.FirstName != "" || got.Properties["plan"] != "pro" {
		t.Fatalf("Get: %+v %v", got, err)
	}
	off := false
	if err := c.Contacts.Update(ctx, "con_1", ContactParams{Unsubscribed: &off, Properties: map[string]any{"plan": nil}}); err != nil {
		t.Fatal(err)
	}
	if v, ok := rec.bodies[2]["unsubscribed"]; !ok || v != false {
		t.Errorf("update body %v", rec.bodies[2])
	}
	if v, ok := rec.bodies[2]["properties"].(map[string]any)["plan"]; !ok || v != nil {
		t.Errorf("a nil property must go as null: %v", rec.bodies[2])
	}
	if err := c.Contacts.AddToSegment(ctx, "con_1", "seg_2"); err != nil {
		t.Fatal(err)
	}
	if err := c.Contacts.RemoveFromSegment(ctx, "con_1", "seg_2"); err != nil {
		t.Fatal(err)
	}
	if err := c.Contacts.Delete(ctx, "con_1"); err != nil {
		t.Fatal(err)
	}

	rec.answer = `{"object":"segment","id":"seg_1","name":"News"}`
	seg, err := c.Segments.Create(ctx, "News")
	if err != nil || seg.ID != "seg_1" || seg.Name != "News" {
		t.Fatalf("segment Create: %+v %v", seg, err)
	}
	if _, err := c.Segments.Get(ctx, "seg_1"); err != nil {
		t.Fatal(err)
	}
	if err := c.Segments.Rename(ctx, "seg_1", "VIP"); err != nil {
		t.Fatal(err)
	}
	if err := c.Segments.Delete(ctx, "seg_1"); err != nil {
		t.Fatal(err)
	}
	rec.answer = `{"object":"list","has_more":false,"data":[{"id":"x","name":"n","email":"e"}]}`
	if page, err := c.Contacts.List(ctx, PageParams{Limit: 2}); err != nil || len(page.Data) != 1 {
		t.Fatalf("List: %+v %v", page, err)
	}
	if page, err := c.Contacts.Segments(ctx, "con_1", PageParams{}); err != nil || page.Data[0].Name != "n" {
		t.Fatalf("Segments: %+v %v", page, err)
	}
	if page, err := c.Segments.List(ctx, PageParams{}); err != nil || len(page.Data) != 1 {
		t.Fatalf("segment List: %+v %v", page, err)
	}
	if page, err := c.Segments.Contacts(ctx, "seg_1", PageParams{After: "con_9"}); err != nil || page.Data[0].Email != "e" {
		t.Fatalf("segment Contacts: %+v %v", page, err)
	}
	rec.check(t, "POST /v1/contacts", "GET /v1/contacts/ada@example.com", "PATCH /v1/contacts/con_1",
		"POST /v1/contacts/con_1/segments/seg_2", "DELETE /v1/contacts/con_1/segments/seg_2", "DELETE /v1/contacts/con_1",
		"POST /v1/segments", "GET /v1/segments/seg_1", "PATCH /v1/segments/seg_1", "DELETE /v1/segments/seg_1",
		"GET /v1/contacts?limit=2", "GET /v1/contacts/con_1/segments", "GET /v1/segments", "GET /v1/segments/seg_1/contacts?after=con_9")
}

func TestBroadcasts(t *testing.T) {
	rec := &recorder{answer: `{"object":"broadcast","id":"brd_1","name":"June","segment_id":null,"status":"failed","scheduled_at":null,"sent_at":null,"recipients":40,"skipped":2,"last_error":"insufficient_credits"}`}
	c := newTestClient(t, rec)
	ctx := context.Background()

	id, err := c.Broadcasts.Create(ctx, BroadcastParams{SegmentID: "seg_1", From: "Acme <news@mail.acme.com>",
		Subject: "Hi {{{contact.first_name|there}}}", HTML: "<p>News</p>"})
	if err != nil || id != "brd_1" {
		t.Fatalf("Create: %q %v", id, err)
	}
	if _, ok := rec.bodies[0]["send"]; ok {
		t.Error("a draft must not carry send")
	}
	if err := c.Broadcasts.Update(ctx, "brd_1", BroadcastParams{Subject: "New"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Broadcasts.Send(ctx, "brd_1"); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2027, 1, 20, 10, 0, 0, 0, time.FixedZone("WAT", 3600))
	if err := c.Broadcasts.Schedule(ctx, "brd_1", at); err != nil {
		t.Fatal(err)
	}
	if rec.bodies[3]["scheduled_at"] != "2027-01-20T09:00:00Z" {
		t.Errorf("schedule body %v", rec.bodies[3])
	}
	if err := c.Broadcasts.Cancel(ctx, "brd_1"); err != nil {
		t.Fatal(err)
	}
	got, err := c.Broadcasts.Get(ctx, "brd_1")
	if err != nil || got.Status != "failed" || got.Recipients != 40 || got.Skipped != 2 ||
		got.LastError != "insufficient_credits" || got.SegmentID != "" || got.SentAt != nil {
		t.Fatalf("Get: %+v %v", got, err)
	}
	if _, err := c.Broadcasts.Duplicate(ctx, "brd_1"); err != nil {
		t.Fatal(err)
	}
	if err := c.Broadcasts.Delete(ctx, "brd_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Broadcasts.Create(ctx, BroadcastParams{SegmentID: "seg_1", Send: true, ScheduledAt: &at}); err != nil {
		t.Fatal(err)
	}
	if rec.bodies[8]["send"] != true || rec.bodies[8]["scheduled_at"] == nil {
		t.Errorf("create and send body %v", rec.bodies[8])
	}
	rec.answer = `{"object":"list","has_more":false,"data":[{"id":"brd_1","status":"sent"}]}`
	if page, err := c.Broadcasts.List(ctx, PageParams{Limit: 3}); err != nil || page.Data[0].Status != "sent" {
		t.Fatalf("List: %+v %v", page, err)
	}
	rec.check(t, "POST /v1/broadcasts", "PATCH /v1/broadcasts/brd_1", "POST /v1/broadcasts/brd_1/send",
		"POST /v1/broadcasts/brd_1/send", "POST /v1/broadcasts/brd_1/cancel", "GET /v1/broadcasts/brd_1",
		"POST /v1/broadcasts/brd_1/duplicate", "DELETE /v1/broadcasts/brd_1", "POST /v1/broadcasts", "GET /v1/broadcasts?limit=3")
}

func TestImportAndTestSend(t *testing.T) {
	rec := &recorder{answer: `{"object":"contact_import","created":1,"existing":1,"invalid":[{"index":2,"reason":"email is not a valid address"}]}`}
	c := newTestClient(t, rec)
	ctx := context.Background()

	got, err := c.Contacts.Import(ctx, []ContactParams{{Email: "ada@example.com"}, {Email: "bob@example.com"}, {Email: "bad"}}, "seg_1")
	if err != nil || got.Created != 1 || got.Existing != 1 || len(got.Invalid) != 1 || got.Invalid[0].Index != 2 {
		t.Fatalf("Import: %+v %v", got, err)
	}
	if rec.bodies[0]["segment_id"] != "seg_1" || len(rec.bodies[0]["contacts"].([]any)) != 3 {
		t.Errorf("import body %v", rec.bodies[0])
	}
	if _, err := c.Contacts.Import(ctx, []ContactParams{{Email: "ada@example.com"}}, ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := rec.bodies[1]["segment_id"]; ok {
		t.Error("empty segment_id was sent")
	}

	rec.answer = `{"object":"list","data":[{"id":"em_1"}]}`
	ids, err := c.Broadcasts.Test(ctx, "brd_1", []string{"me@example.com"})
	if err != nil || len(ids) != 1 || ids[0] != "em_1" {
		t.Fatalf("Test: %v %v", ids, err)
	}
	rec.check(t, "POST /v1/contacts/import", "POST /v1/contacts/import", "POST /v1/broadcasts/brd_1/test")
}
