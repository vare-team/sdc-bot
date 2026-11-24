package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"sdc/uplog"
)

const listenAddr = "127.0.0.1:7373"

//go:embed templates/*.html
var tmplFS embed.FS

type server struct {
	log   *uplog.Log
	index *template.Template
	guild *template.Template
	path  string
}

type page struct {
	Title      string
	Path       string
	Error      string
	Patterns   []uplog.GuildPattern
	Guild      *uplog.GuildPattern
	Recent     []uplog.Event
	TotalBumps int
}

func main() {
	path := uplog.DefaultPath
	if len(os.Args) > 1 && strings.TrimSpace(os.Args[1]) != "" {
		path = os.Args[1]
	}

	ul, err := uplog.Open(path)
	if err != nil {
		log.Fatalf("uplog: %v", err)
	}
	defer ul.Close()

	indexT, guildT, err := parseTemplates()
	if err != nil {
		log.Fatalf("templates: %v", err)
	}

	s := &server{log: ul, index: indexT, guild: guildT, path: path}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.indexPage)
	mux.HandleFunc("/g/", s.guildPage)

	fmt.Printf("upadmin %s\nhttp://%s\n", path, listenAddr)
	if err := http.ListenAndServe(listenAddr, mux); err != nil {
		log.Fatal(err)
	}
}

func parseTemplates() (indexT, guildT *template.Template, err error) {
	base := template.New("").Funcs(funcMap())
	layout, err := base.ParseFS(tmplFS, "templates/layout.html")
	if err != nil {
		return nil, nil, err
	}
	indexT, err = template.Must(layout.Clone()).ParseFS(tmplFS, "templates/index.html")
	if err != nil {
		return nil, nil, err
	}
	guildT, err = template.Must(layout.Clone()).ParseFS(tmplFS, "templates/guild.html")
	if err != nil {
		return nil, nil, err
	}
	return indexT, guildT, nil
}

func (s *server) indexPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	events, err := s.log.All(ctx)
	p := page{Title: "SDC ups", Path: s.path}
	if err != nil {
		p.Error = err.Error()
		s.exec(w, s.index, p, http.StatusInternalServerError)
		return
	}
	p.Patterns = uplog.Analyze(events)
	p.TotalBumps = len(events)
	p.Recent = recent(events, 80)
	s.exec(w, s.index, p, http.StatusOK)
}

func (s *server) guildPage(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/g/")
	id = strings.Trim(id, "/")
	if id == "" {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	events, err := s.log.ByGuild(ctx, id)
	p := page{Path: s.path, Title: id}
	if err != nil {
		p.Error = err.Error()
		s.exec(w, s.guild, p, http.StatusInternalServerError)
		return
	}
	if len(events) == 0 {
		p.Error = "Нет апов этой гильдии в логе."
		s.exec(w, s.guild, p, http.StatusNotFound)
		return
	}
	g := uplog.AnalyzeGuild(events)
	p.Guild = &g
	if g.GuildName != "" {
		p.Title = g.GuildName
	}
	s.exec(w, s.guild, p, http.StatusOK)
}

func (s *server) exec(w http.ResponseWriter, t *template.Template, p page, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, "layout.html", p); err != nil {
		log.Printf("template: %v", err)
	}
}

func recent(events []uplog.Event, n int) []uplog.Event {
	if n > len(events) {
		n = len(events)
	}
	out := make([]uplog.Event, n)
	for i := 0; i < n; i++ {
		out[i] = events[len(events)-1-i]
	}
	return out
}

func funcMap() template.FuncMap {
	return template.FuncMap{
		"strength": uplog.StrengthLabel,
		"dur":      uplog.FormatDuration,
		"delay":    uplog.FormatDelay,
		"color":    uplog.ColorIndex,
		"ms": func(v int64) string {
			x := v
			return uplog.FormatDelay(&x)
		},
		"msTime": func(ms int64) string {
			return time.UnixMilli(ms).Local().Format("02.01 15:04:05.000")
		},
		"msTimeMilli": func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			return t.Local().Format("02.01.2006 15:04:05")
		},
		"joinStr": strings.Join,
		"joinUsers": func(ids []uplog.Identity, n int) string {
			parts := make([]string, 0, n)
			for i, id := range ids {
				if i >= n {
					parts = append(parts, "…")
					break
				}
				name := id.Name
				if name == "" {
					name = id.ID
				}
				parts = append(parts, name)
			}
			return strings.Join(parts, " · ")
		},
		"guildName": func(g uplog.GuildPattern) string {
			if g.GuildName != "" {
				return g.GuildName
			}
			return g.GuildID
		},
		"subTime": func(a, b time.Time) time.Duration {
			return a.Sub(b)
		},
		"delayBar": func(ms *int64) template.HTML {
			if ms == nil {
				return ""
			}
			v := *ms
			if v < 0 {
				v = -v
			}
			pct := int(v / 200)
			if pct > 100 {
				pct = 100
			}
			if pct < 2 {
				pct = 2
			}
			cls := "bar"
			if *ms >= 0 && *ms < 1000 {
				cls = "bar hot"
			}
			return template.HTML(fmt.Sprintf(`<div class="%s"><i style="width:%d%%"></i></div>`, cls, pct))
		},
	}
}
