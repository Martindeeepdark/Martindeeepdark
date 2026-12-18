// Command profile refreshes the public activity sections without touching the introduction.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

const owner = "Martindeeepdark"
const query = `query($login:String!, $cursor:String) {
 user(login:$login){
  contributionsCollection { contributionCalendar {totalContributions weeks {contributionDays {date contributionCount}}} }
  repositories(first:50,after:$cursor,ownerAffiliations:[OWNER],privacy:PUBLIC,isFork:false) {
   pageInfo {endCursor hasNextPage}
   nodes {name isArchived isPrivate isFork pushedAt primaryLanguage{name}
    releases(first:10) {nodes {tagName url publishedAt isDraft isPrerelease}}
   }
  }
 }
}`

type Day struct {
	Date              string
	ContributionCount int
}
type Calendar struct {
	TotalContributions int
	Weeks              []struct{ ContributionDays []Day }
}
type Release struct {
	TagName, URL, PublishedAt string
	IsDraft, IsPrerelease     bool
	Repo                      string
}
type Repo struct {
	Name, PushedAt                string
	IsArchived, IsPrivate, IsFork bool
	PrimaryLanguage               struct{ Name string }
	Releases                      struct{ Nodes []Release }
}
type Page struct {
	Errors []json.RawMessage
	Data   struct {
		User struct {
			ContributionsCollection struct{ ContributionCalendar Calendar }
			Repositories            struct {
				Nodes    []Repo
				PageInfo struct {
					EndCursor   string
					HasNextPage bool
				}
			}
		}
	}
}

func fetch(cursor *string) (Page, error) {
	var p Page
	if len(os.Args) == 2 {
		b, err := os.ReadFile(os.Args[1])
		if err != nil {
			return p, err
		}
		err = json.Unmarshal(b, &p)
		return p, err
	}
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		return p, fmt.Errorf("GH_TOKEN is required")
	}
	b, err := json.Marshal(map[string]any{"query": query, "variables": map[string]any{"login": owner, "cursor": cursor}})
	if err != nil {
		return p, err
	}
	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(b))
	if err != nil {
		return p, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return p, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return p, fmt.Errorf("GitHub API %s", resp.Status)
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&p)
	return p, err
}
func validate(c Calendar) error {
	total := 0
	var prev time.Time
	if len(c.Weeks) < 52 || len(c.Weeks) > 54 {
		return fmt.Errorf("unexpected week count")
	}
	for i, w := range c.Weeks {
		if len(w.ContributionDays) == 0 {
			return fmt.Errorf("empty week")
		}
		for j, d := range w.ContributionDays {
			t, err := time.Parse("2006-01-02", d.Date)
			if err != nil || (!prev.IsZero() && !t.Equal(prev.AddDate(0, 0, 1))) || d.ContributionCount < 0 || ((i != 0 || j != 0) && (t.Weekday() == time.Sunday) != (j == 0)) {
				return fmt.Errorf("invalid date %q", d.Date)
			}
			prev = t
			total += d.ContributionCount
		}
	}
	if total != c.TotalContributions {
		return fmt.Errorf("incomplete contributions")
	}
	return nil
}

var safeName = regexp.MustCompile("^[a-zA-Z0-9_.+-]+$")

func activity(repos []Repo) string {
	var releases []Release
	var current []Repo
	langs := map[string]int{}
	base := "https://github.com/" + owner + "/"
	for _, r := range repos {
		if r.IsPrivate || r.IsFork || r.IsArchived || strings.EqualFold(r.Name, owner) || !safeName.MatchString(r.Name) {
			continue
		}
		if l := r.PrimaryLanguage.Name; l != "" {
			langs[l]++
		}
		if r.PushedAt != "" {
			current = append(current, r)
		}
		for _, rel := range r.Releases.Nodes {
			if rel.IsDraft || rel.IsPrerelease || len(rel.PublishedAt) < 10 || !safeName.MatchString(rel.TagName) || rel.URL != base+r.Name+"/releases/tag/"+rel.TagName {
				continue
			}
			rel.Repo = r.Name
			releases = append(releases, rel)
		}
	}
	sort.SliceStable(releases, func(i, j int) bool { return releases[i].PublishedAt > releases[j].PublishedAt })
	sort.SliceStable(current, func(i, j int) bool { return current[i].PushedAt > current[j].PushedAt })
	var links, names, stats []string
	for _, r := range current[:min(3, len(current))] {
		links = append(links, fmt.Sprintf("[%s](%s%s)", r.Name, base, r.Name))
	}
	for k := range langs {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := names[i], names[j]
		return langs[a] > langs[b] || langs[a] == langs[b] && a < b
	})
	for _, l := range names[:min(5, len(names))] {
		stats = append(stats, fmt.Sprintf("%s × %d", l, langs[l]))
	}
	var out strings.Builder
	fmt.Fprint(&out, "### 最近发布\n\n")
	for _, r := range releases[:min(3, len(releases))] {
		fmt.Fprintf(&out, "- %s　[%s %s](%s)\n", r.PublishedAt[:10], r.Repo, r.TagName, r.URL)
	}
	fmt.Fprintf(&out, "\n**最近推送**　%s\n\n**公开原创仓库的主语言**　%s", strings.Join(links, " · "), strings.Join(stats, "　"))
	return out.String()
}
func patch(s, block string) (string, error) {
	const start = "<!-- activity:begin -->"
	const end = "<!-- activity:end -->"
	a, b := strings.Index(s, start), strings.Index(s, end)
	if a < 0 || b < a+len(start) || strings.Count(s, start) != 1 || strings.Count(s, end) != 1 {
		return "", fmt.Errorf("invalid activity markers")
	}
	return s[:a+len(start)] + "\n" + block + "\n" + s[b:], nil
}
func run() error {
	var cursor *string
	var c Calendar
	var repos []Repo
	for {
		p, err := fetch(cursor)
		if err != nil {
			return err
		}
		if len(p.Errors) > 0 {
			return fmt.Errorf("GraphQL errors: %s", p.Errors)
		}
		if cursor == nil {
			c = p.Data.User.ContributionsCollection.ContributionCalendar
		}
		page := p.Data.User.Repositories
		repos = append(repos, page.Nodes...)
		if !page.PageInfo.HasNextPage {
			break
		}
		if page.PageInfo.EndCursor == "" || cursor != nil && page.PageInfo.EndCursor == *cursor || len(os.Args) == 2 {
			return fmt.Errorf("incomplete pagination")
		}
		cursor = &page.PageInfo.EndCursor
	}
	if err := validate(c); err != nil {
		return err
	}
	if len(repos) == 0 {
		return fmt.Errorf("empty repository list")
	}
	before, err := os.ReadFile("README.md")
	if err != nil {
		return err
	}
	after, err := patch(string(before), activity(repos))
	if err != nil {
		return err
	}
	for name, body := range map[string]string{"README.md": after, "assets/day.svg": draw(c, false), "assets/night.svg": draw(c, true)} {
		if err := os.WriteFile(name, []byte(body), 0644); err != nil {
			return err
		}
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
