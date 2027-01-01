package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// call is one request the fake API got.
type call struct {
	method, path, auth, agent string
	body                      map[string]any
}

// fakeAPI answers like the Robase API.
func fakeAPI(t *testing.T) (*httptest.Server, *[]call) {
	t.Helper()
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := call{method: r.Method, path: r.URL.RequestURI(), auth: r.Header.Get("Authorization"), agent: r.Header.Get("User-Agent")}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &c.body)
		calls = append(calls, c)
		w.Header().Set("Content-Type", "application/json")
		domain := `{"id":"dom_1","name":"mail.example.com","status":"pending","region":"eu-west-1","created_at":"2027-01-01T08:00:00Z",
			"records":[{"record":"SPF","name":"send.mail.example.com","type":"MX","value":"feedback-smtp.eu-west-1.amazonses.com","ttl":"Auto","priority":10,"status":"pending"}]}`
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/emails":
			_, _ = w.Write([]byte(`{"id":"em_1"}`))
		case r.Method == "GET" && r.URL.Path == "/v1/emails":
			_, _ = w.Write([]byte(`{"object":"list","has_more":true,"data":[{"id":"em_1","from":"a@x.test","to":["ada@example.com"],"subject":"Hi","last_event":"delivered","created_at":"2027-01-01T08:00:00Z"}]}`))
		case r.Method == "GET" && r.URL.Path == "/v1/emails/em_1":
			_, _ = w.Write([]byte(`{"id":"em_1","from":"a@x.test","to":["ada@example.com"],"subject":"Hi","last_event":"delivered","created_at":"2027-01-01T08:00:00Z"}`))
		case r.Method == "GET" && r.URL.Path == "/v1/domains":
			_, _ = w.Write([]byte(`{"object":"list","data":[` + domain + `]}`))
		case r.Method == "DELETE" && r.URL.Path == "/v1/domains/dom_1":
			w.WriteHeader(http.StatusNoContent)
		case strings.HasPrefix(r.URL.Path, "/v1/domains"):
			_, _ = w.Write([]byte(domain))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"type":"not_found","message":"email not found"}}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

// cli runs the program against the fake API.
func cli(t *testing.T, base string, args ...string) (code int, out, errOut string) {
	t.Helper()
	env := map[string]string{"ROBASE_API_KEY": "robe_test_key", "ROBASE_BASE_URL": base}
	var stdout, stderr bytes.Buffer
	code = run(args, func(k string) string { return env[k] }, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestSendEmail(t *testing.T) {
	srv, calls := fakeAPI(t)
	code, out, errOut := cli(t, srv.URL, "emails", "send", "--from", "Acme <a@x.test>", "--to", "ada@example.com,bo@example.com",
		"--to", "cy@example.com", "--subject", "Hi", "--text", "Hello")
	if code != 0 || strings.TrimSpace(out) != "em_1" {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	c := (*calls)[0]
	if c.method != "POST" || c.path != "/v1/emails" || c.auth != "Bearer robe_test_key" || !strings.HasPrefix(c.agent, "robase-cli/") {
		t.Fatalf("request: %+v", c)
	}
	if to, _ := c.body["to"].([]any); len(to) != 3 || c.body["from"] != "Acme <a@x.test>" || c.body["text"] != "Hello" {
		t.Fatalf("body: %v", c.body)
	}

	file := filepath.Join(t.TempDir(), "body.html")
	if err := os.WriteFile(file, []byte("<p>Hello</p>"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = cli(t, srv.URL, "emails", "send", "--json", "--from", "a@x.test", "--to", "ada@example.com", "--subject", "Hi", "--html-file", file)
	if code != 0 || !strings.Contains(out, `"id": "em_1"`) || (*calls)[1].body["html"] != "<p>Hello</p>" {
		t.Fatalf("html file: code %d, out %q", code, out)
	}

	// A send with a missing part makes no request.
	code, _, errOut = cli(t, srv.URL, "emails", "send", "--from", "a@x.test", "--to", "ada@example.com", "--subject", "Hi")
	if code != 1 || !strings.Contains(errOut, "--from, --to, --subject") || len(*calls) != 2 {
		t.Fatalf("no body: code %d, err %q, calls %d", code, errOut, len(*calls))
	}
}

func TestReadEmails(t *testing.T) {
	srv, calls := fakeAPI(t)
	code, out, _ := cli(t, srv.URL, "emails", "list", "--limit", "5")
	if code != 0 || !strings.Contains(out, "delivered") || !strings.Contains(out, "Next page: --after em_1") || (*calls)[0].path != "/v1/emails?limit=5" {
		t.Fatalf("list: code %d, out %q", code, out)
	}
	// A flag can come after the ID.
	code, out, _ = cli(t, srv.URL, "emails", "get", "em_1", "--json")
	if code != 0 || !strings.Contains(out, `"last_event": "delivered"`) {
		t.Fatalf("get: code %d, out %q", code, out)
	}
	code, _, errOut := cli(t, srv.URL, "emails", "get", "em_9")
	if code != 1 || !strings.Contains(errOut, "not_found") {
		t.Fatalf("unknown: code %d, err %q", code, errOut)
	}
}

func TestDomains(t *testing.T) {
	srv, calls := fakeAPI(t)
	code, out, _ := cli(t, srv.URL, "domains", "list")
	if code != 0 || !strings.Contains(out, "mail.example.com") {
		t.Fatalf("list: %d %q", code, out)
	}
	code, out, _ = cli(t, srv.URL, "domains", "create", "mail.example.com")
	if code != 0 || !strings.Contains(out, "10 feedback-smtp.eu-west-1.amazonses.com") || (*calls)[1].body["name"] != "mail.example.com" {
		t.Fatalf("create: %d %q", code, out)
	}
	if code, _, _ = cli(t, srv.URL, "domains", "verify", "dom_1"); code != 0 || (*calls)[2].method != "POST" || (*calls)[2].path != "/v1/domains/dom_1/verify" {
		t.Fatalf("verify: %d %+v", code, (*calls)[2])
	}
	if code, _, _ = cli(t, srv.URL, "domains", "get", "dom_1"); code != 0 || (*calls)[3].method != "GET" {
		t.Fatalf("get: %d", code)
	}
	code, out, _ = cli(t, srv.URL, "domains", "delete", "dom_1")
	if code != 0 || strings.TrimSpace(out) != "Deleted dom_1" || (*calls)[4].method != "DELETE" {
		t.Fatalf("delete: %d %q", code, out)
	}
}

func TestUsage(t *testing.T) {
	srv, calls := fakeAPI(t)
	if code, out, _ := cli(t, srv.URL); code != 0 || !strings.Contains(out, "robase emails send") {
		t.Fatalf("help: %d", code)
	}
	if code, out, _ := cli(t, srv.URL, "version"); code != 0 || !strings.HasPrefix(out, "robase ") {
		t.Fatalf("version: %d %q", code, out)
	}
	for _, args := range [][]string{{"emails"}, {"emails", "fly"}, {"domains", "get"}, {"emails", "list", "--nope"}, {"domains", "delete", "a", "b"}} {
		if code, _, errOut := cli(t, srv.URL, args...); code != 2 || !strings.Contains(errOut, "Usage:") {
			t.Fatalf("%v: code %d", args, code)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("a wrong call reached the API: %+v", *calls)
	}
	// With no key the program stops first.
	var stdout, stderr bytes.Buffer
	if code := run([]string{"emails", "list"}, func(string) string { return "" }, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "ROBASE_API_KEY") {
		t.Fatalf("no key: %d %q", code, stderr.String())
	}
}
