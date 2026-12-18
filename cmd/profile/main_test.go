package main

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

func TestPatch(t *testing.T) {
	before := "intro\n<!-- activity:begin -->\nold\n<!-- activity:end -->\nafter"
	result, err := patch(before, "new")
	if err != nil || result != strings.Replace(before, "old", "new", 1) {
		t.Fatal(err, result)
	}
	if _, err = patch(before+before, "again"); err == nil {
		t.Fatal("duplicate markers")
	}
	if _, err = patch("intro", "again"); err == nil {
		t.Fatal("missing markers")
	}
}
func TestVisible(t *testing.T) {
	r := Repo{Name: "go-start", PushedAt: "2026-12-18"}
	r.PrimaryLanguage.Name = "Go"
	for _, s := range []string{"01", "03", "04", "02", "05", "06"} {
		r.Releases.Nodes = append(r.Releases.Nodes, Release{TagName: s, URL: "https://github.com/" + owner + "/go-start/releases/tag/" + s, PublishedAt: "2026-12-" + s, IsDraft: s == "06", IsPrerelease: s == "05"})
	}
	s := activity([]Repo{r, {Name: "fork", IsFork: true, PushedAt: "2026"}, {Name: "hidden", IsPrivate: true, PushedAt: "2026"}, {Name: owner, PushedAt: "2026"}})
	if strings.Contains(s, "hidden") || strings.Contains(s, "fork") || strings.Contains(s, "2026-12-01") || strings.Contains(s, "2026-12-05") || strings.Contains(s, "2026-12-06") || strings.Count(s, "releases/tag") != 3 || !strings.Contains(s, "Go × 1") || strings.Index(s, "12-04") > strings.Index(s, "12-03") {
		t.Fatal(s)
	}
}
func TestCalendar(t *testing.T) {
	var c Calendar
	start := time.Date(2025, 12, 14, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 370; i++ {
		if i%7 == 0 {
			c.Weeks = append(c.Weeks, struct{ ContributionDays []Day }{})
		}
		w := &c.Weeks[i/7]
		w.ContributionDays = append(w.ContributionDays, Day{start.AddDate(0, 0, i).Format("2006-01-02"), i % 7})
		c.TotalContributions += i % 7
	}
	if err := validate(c); err != nil {
		t.Fatal(err)
	}
	for _, night := range []bool{false, true} {
		s := draw(c, night)
		var root struct{ XMLName xml.Name }
		if err := xml.Unmarshal([]byte(s), &root); err != nil || root.XMLName.Local != "svg" || strings.Count(s, "<title>") != 370 || strings.Contains(s, "<script") {
			t.Fatal("invalid SVG", err)
		}
	}
	c.TotalContributions++
	if validate(c) == nil {
		t.Fatal("mismatched total")
	}
	c.TotalContributions--
	c.Weeks[0].ContributionDays[2].Date = "bad"
	if validate(c) == nil {
		t.Fatal("invalid day")
	}
}
