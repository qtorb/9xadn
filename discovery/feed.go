// Package discovery compares public arXiv RSS metadata offline.
package discovery

import (
	"encoding/xml"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Paper struct {
	ID, Title     string
	Sources, Tags []string
}
type Feed struct {
	Channel, Date string
	Papers        []Paper
}
type Result struct {
	Feeds                   []Feed
	Rows, Duplicates, Known int
	New, Updated, All       []Paper
}

var invalid = errors.New("invalid or unsupported arXiv feed")
var link = regexp.MustCompile(`^https://arxiv\.org/abs/([0-9]{4}\.[0-9]{4,5})(v[0-9]+)?$`)

func Parse(raw []byte) (Feed, error) {
	var f Feed
	if len(raw) > 4<<20 {
		return f, invalid
	}
	var rss struct {
		XMLName xml.Name `xml:"rss"`
		Channel []struct {
			Title string `xml:"title"`
			Date  string `xml:"pubDate"`
			Items []struct {
				Title string `xml:"title"`
				Link  string `xml:"link"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if xml.Unmarshal(raw, &rss) != nil || len(rss.Channel) != 1 {
		return f, invalid
	}
	c := rss.Channel[0]
	f.Channel = strings.TrimSuffix(c.Title, " updates on arXiv.org")
	if (f.Channel != "cs.MA" && f.Channel != "cs.AI") || len(c.Items) > 2000 {
		return Feed{}, invalid
	}
	date, err := time.Parse(time.RFC1123Z, c.Date)
	if err != nil {
		return Feed{}, invalid
	}
	f.Date = date.UTC().Format(time.DateOnly)
	for _, item := range c.Items {
		m := link.FindStringSubmatch(item.Link)
		title := strings.Join(strings.Fields(item.Title), " ")
		if m == nil || title == "" || len(title) > 1024 {
			return Feed{}, invalid
		}
		f.Papers = append(f.Papers, Paper{ID: m[1], Title: title, Sources: []string{f.Channel}})
	}
	return f, nil
}

var topics = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"Cooperació", regexp.MustCompile(`(?i)collective|cooperat|collaborat|coordinat|negotiat`)},
	{"Adaptació", regexp.MustCompile(`(?i)adapt|evolv|evolution|lifelong`)},
	{"Memòria", regexp.MustCompile(`(?i)memory|memories|forgetting`)},
	{"Decisions", regexp.MustCompile(`(?i)decision|allocation|planning|bargain|reward`)},
	{"Multiagent", regexp.MustCompile(`(?i)multi[- ]?agent`)},
}

func Compare(previous, current []Feed) Result {
	old := map[string]string{}
	for _, f := range previous {
		for _, p := range f.Papers {
			if _, ok := old[p.ID]; !ok {
				old[p.ID] = p.Title
			}
		}
	}
	var r Result
	index := map[string]int{}
	for _, f := range current {
		r.Feeds = append(r.Feeds, Feed{Channel: f.Channel, Date: f.Date})
		for _, p := range f.Papers {
			r.Rows++
			if k, found := index[p.ID]; found {
				r.Duplicates++
				first := &r.All[k]
				if len(first.Sources) == 1 && first.Sources[0] != f.Channel {
					first.Sources = append(first.Sources, f.Channel)
				}
				continue
			}
			for _, t := range topics {
				if t.pattern.MatchString(p.Title) {
					p.Tags = append(p.Tags, t.name)
				}
			}
			index[p.ID] = len(r.All)
			r.All = append(r.All, p)
		}
	}
	sort.SliceStable(r.All, func(i, j int) bool { return len(r.All[i].Tags) > len(r.All[j].Tags) })
	for _, p := range r.All {
		if title, seen := old[p.ID]; !seen {
			r.New = append(r.New, p)
		} else if title != p.Title {
			r.Updated = append(r.Updated, p)
		} else {
			r.Known++
		}
	}
	return r
}
