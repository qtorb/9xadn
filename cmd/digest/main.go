package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/qtorb/9xadn/discovery"
	"io"
	"log"
	"os"
	"strings"
)

//go:embed report.html
var page []byte

func feeds(files string) []discovery.Feed {
	if files == "" {
		return nil
	}
	paths := strings.Split(files, ",")
	if len(paths) > 2 {
		log.Fatal("maximum two files per snapshot")
	}
	var list []discovery.Feed
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			log.Fatal("cannot read feed")
		}
		raw, err := io.ReadAll(io.LimitReader(f, (4<<20)+1))
		f.Close()
		if err != nil {
			log.Fatal("read error")
		}
		feed, err := discovery.Parse(raw)
		if err != nil {
			log.Fatal(err)
		}
		list = append(list, feed)
	}
	return list
}
func main() {
	before := flag.String("previous", "", "previous RSS files, comma-separated")
	now := flag.String("current", "", "current RSS files, comma-separated")
	out := flag.String("out", "digest.html", "new report path")
	flag.Parse()
	if *now == "" {
		log.Fatal("missing -current")
	}
	old, newFeeds := feeds(*before), feeds(*now)
	r := discovery.Compare(old, newFeeds)
	data, err := json.Marshal(struct {
		Report   discovery.Result
		Baseline bool
	}{r, len(old) == 0})
	if err != nil {
		log.Fatal(err)
	}
	html := bytes.Replace(page, []byte("{{DATA}}"), data, 1)
	f, err := os.OpenFile(*out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		log.Fatal(err)
	}
	if _, err = f.Write(html); err != nil {
		log.Fatal(err)
	}
	if err = f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("rows=%d unique=%d duplicates=%d unseen=%d changed_titles=%d known=%d\n", r.Rows, len(r.All), r.Duplicates, len(r.New), len(r.Updated), r.Known)
}
