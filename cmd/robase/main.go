// Command robase sends email and manages domains
// from a terminal.
//
//	go install github.com/mantissatech/robase-sdk-go/cmd/robase@latest
//	export ROBASE_API_KEY=robe_...
//	robase emails send --from you@example.com --to ada@example.com --subject Hi --text Hello
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	robase "github.com/mantissatech/robase-sdk-go"
)

const usage = `Usage: robase <group> <command> [flags]

Emails:
  robase emails send --from A --to B --subject S (--text T | --html H | --html-file F)
  robase emails get ID
  robase emails list [--limit N] [--after ID]

Domains:
  robase domains list
  robase domains create NAME
  robase domains get ID
  robase domains verify ID
  robase domains delete ID

Flags for each command:
  --json    Print the API answer as JSON

Settings:
  ROBASE_API_KEY     Your API key (needed)
  ROBASE_BASE_URL    Another API address (optional)
`

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// errUsage is a call with wrong arguments.
var errUsage = errors.New("usage")

// app holds the client and the output.
type app struct {
	client *robase.Client
	out    io.Writer
	json   bool
}

// run is the program. It returns the exit code.
func run(args []string, env func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintln(stdout, "robase "+robase.Version)
		return 0
	}
	if len(args) < 2 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	key := env("ROBASE_API_KEY")
	if key == "" {
		fmt.Fprintln(stderr, "Set ROBASE_API_KEY first.")
		return 2
	}
	opts := []robase.Option{robase.WithUserAgent("robase-cli/" + robase.Version)}
	if base := env("ROBASE_BASE_URL"); base != "" {
		opts = append(opts, robase.WithBaseURL(base))
	}
	client, err := robase.New(key, opts...)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	a := &app{client: client, out: stdout}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	switch args[0] + " " + args[1] {
	case "emails send":
		err = a.sendEmail(ctx, args[2:], stderr)
	case "emails get":
		err = a.getEmail(ctx, args[2:], stderr)
	case "emails list":
		err = a.listEmails(ctx, args[2:], stderr)
	case "domains list":
		err = a.listDomains(ctx, args[2:], stderr)
	case "domains create":
		err = a.oneDomain(ctx, args[2:], stderr, client.Domains.Create)
	case "domains get":
		err = a.oneDomain(ctx, args[2:], stderr, client.Domains.Get)
	case "domains verify":
		err = a.oneDomain(ctx, args[2:], stderr, client.Domains.Verify)
	case "domains delete":
		err = a.deleteDomain(ctx, args[2:], stderr)
	default:
		err = errUsage
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage) || errors.Is(err, flag.ErrHelp):
		fmt.Fprint(stderr, usage)
		return 2
	}
	fmt.Fprintln(stderr, err)
	return 1
}

// flags makes a flag set with --json.
func (a *app) flags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	fs.BoolVar(&a.json, "json", false, "print JSON")
	return fs
}

// parse reads flags before and after the arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var rest []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, errUsage
		}
		if fs.NArg() == 0 {
			return rest, nil
		}
		rest = append(rest, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// print writes JSON or runs the text printer.
func (a *app) print(v any, text func(w *tabwriter.Writer)) error {
	if a.json {
		enc := json.NewEncoder(a.out)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	text(w)
	return w.Flush()
}

// list is a flag that can repeat.
type list []string

func (l *list) String() string { return strings.Join(*l, ",") }

// Set takes one value or values with commas.
func (l *list) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			*l = append(*l, part)
		}
	}
	return nil
}

func (a *app) sendEmail(ctx context.Context, args []string, stderr io.Writer) error {
	fs := a.flags("emails send", stderr)
	var p robase.SendEmailParams
	var to, cc, bcc, reply list
	var htmlFile string
	fs.StringVar(&p.From, "from", "", "sender")
	fs.Var(&to, "to", "recipient")
	fs.Var(&cc, "cc", "copy")
	fs.Var(&bcc, "bcc", "hidden copy")
	fs.Var(&reply, "reply-to", "reply address")
	fs.StringVar(&p.Subject, "subject", "", "subject")
	fs.StringVar(&p.Text, "text", "", "text body")
	fs.StringVar(&p.HTML, "html", "", "HTML body")
	fs.StringVar(&htmlFile, "html-file", "", "file with the HTML body")
	rest, err := parse(fs, args)
	if err != nil || len(rest) > 0 {
		return errUsage
	}
	if htmlFile != "" {
		body, err := os.ReadFile(htmlFile)
		if err != nil {
			return err
		}
		p.HTML = string(body)
	}
	if p.From == "" || len(to) == 0 || p.Subject == "" || (p.Text == "" && p.HTML == "") {
		return errors.New("give --from, --to, --subject and a body")
	}
	p.To, p.Cc, p.Bcc, p.ReplyTo = to, cc, bcc, reply
	sent, err := a.client.Emails.Send(ctx, p)
	if err != nil {
		return err
	}
	return a.print(sent, func(w *tabwriter.Writer) { fmt.Fprintln(w, sent.ID) })
}

func (a *app) getEmail(ctx context.Context, args []string, stderr io.Writer) error {
	rest, err := parse(a.flags("emails get", stderr), args)
	if err != nil || len(rest) != 1 {
		return errUsage
	}
	e, err := a.client.Emails.Get(ctx, rest[0])
	if err != nil {
		return err
	}
	return a.print(e, func(w *tabwriter.Writer) {
		fmt.Fprintf(w, "ID\t%s\n", e.ID)
		fmt.Fprintf(w, "Status\t%s\n", e.LastEvent)
		fmt.Fprintf(w, "From\t%s\n", e.From)
		fmt.Fprintf(w, "To\t%s\n", strings.Join(e.To, ", "))
		fmt.Fprintf(w, "Subject\t%s\n", e.Subject)
		fmt.Fprintf(w, "Created\t%s\n", e.CreatedAt.Format(time.RFC3339))
	})
}

func (a *app) listEmails(ctx context.Context, args []string, stderr io.Writer) error {
	fs := a.flags("emails list", stderr)
	var p robase.ListEmailsParams
	fs.IntVar(&p.Limit, "limit", 0, "1 to 100")
	fs.StringVar(&p.After, "after", "", "ID of the last email")
	rest, err := parse(fs, args)
	if err != nil || len(rest) > 0 {
		return errUsage
	}
	page, err := a.client.Emails.List(ctx, p)
	if err != nil {
		return err
	}
	return a.print(page, func(w *tabwriter.Writer) {
		fmt.Fprintln(w, "ID\tSTATUS\tTO\tSUBJECT")
		for _, e := range page.Data {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", e.ID, e.LastEvent, strings.Join(e.To, ", "), e.Subject)
		}
		if page.HasMore && len(page.Data) > 0 {
			fmt.Fprintf(w, "\nNext page: --after %s\n", page.Data[len(page.Data)-1].ID)
		}
	})
}

func (a *app) listDomains(ctx context.Context, args []string, stderr io.Writer) error {
	rest, err := parse(a.flags("domains list", stderr), args)
	if err != nil || len(rest) > 0 {
		return errUsage
	}
	domains, err := a.client.Domains.List(ctx)
	if err != nil {
		return err
	}
	if domains == nil {
		domains = []robase.Domain{}
	}
	return a.print(domains, func(w *tabwriter.Writer) {
		fmt.Fprintln(w, "ID\tNAME\tSTATUS")
		for _, d := range domains {
			fmt.Fprintf(w, "%s\t%s\t%s\n", d.ID, d.Name, d.Status)
		}
	})
}

// domainCall is create, get or verify.
type domainCall func(ctx context.Context, arg string, opts ...robase.RequestOption) (*robase.Domain, error)

// oneDomain runs a call and prints the DNS records.
func (a *app) oneDomain(ctx context.Context, args []string, stderr io.Writer, call domainCall) error {
	rest, err := parse(a.flags("domains", stderr), args)
	if err != nil || len(rest) != 1 {
		return errUsage
	}
	d, err := call(ctx, rest[0])
	if err != nil {
		return err
	}
	return a.print(d, func(w *tabwriter.Writer) {
		fmt.Fprintf(w, "%s\t%s\t%s\n", d.ID, d.Name, d.Status)
		if len(d.Records) == 0 {
			return
		}
		fmt.Fprintln(w, "\nTYPE\tNAME\tVALUE\tSTATUS")
		for _, r := range d.Records {
			value := r.Value
			if r.Priority != nil {
				value = fmt.Sprintf("%d %s", *r.Priority, r.Value)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.Type, r.Name, value, r.Status)
		}
	})
}

func (a *app) deleteDomain(ctx context.Context, args []string, stderr io.Writer) error {
	rest, err := parse(a.flags("domains delete", stderr), args)
	if err != nil || len(rest) != 1 {
		return errUsage
	}
	if err := a.client.Domains.Delete(ctx, rest[0]); err != nil {
		return err
	}
	return a.print(map[string]any{"id": rest[0], "deleted": true}, func(w *tabwriter.Writer) {
		fmt.Fprintln(w, "Deleted "+rest[0])
	})
}
