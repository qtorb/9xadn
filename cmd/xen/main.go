// Command xen generates a replayable synthetic experiment offline.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/qtorb/9xadn/lab"
	"io"
	"log"
	"os"
)

//go:embed report.html
var page string

type pair [2]lab.Run

func experiment(seed uint64, days int) pair {
	p := pair{lab.New(true), lab.New(false)}
	for i := range p {
		p[i].Seed = seed
		p[i].Advance(days)
	}
	return p
}
func resume(path string, seed uint64, days int) (pair, error) {
	f, err := os.Open(path)
	if err != nil {
		return pair{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 10000001))
	if err != nil {
		return pair{}, err
	}
	if len(raw) > 10000000 {
		return pair{}, fmt.Errorf("file too large")
	}
	// Only accept exact canonical logs produced by this version and seed.
	n := bytes.Count(raw, []byte(`"Before":`)) / 16
	if n < 1 || n > days {
		return pair{}, fmt.Errorf("invalid duration")
	}
	p := experiment(seed, n)
	expected, err := json.Marshal(p)
	if err != nil || !bytes.Equal(expected, raw) {
		return pair{}, fmt.Errorf("history mismatch")
	}
	for i := range p {
		p[i].Advance(days - n)
	}
	return p, nil
}
func main() {
	days := flag.Int("days", 365, "end day (1-365)")
	seed := flag.Uint64("seed", 1, "synthetic weather seed")
	path := flag.String("resume", "", "previous JSON log")
	out := flag.String("out", "xen", "new file prefix")
	flag.Parse()
	if *days < 1 || *days > 365 {
		log.Fatal("invalid duration")
	}
	var p pair
	if *path != "" {
		var err error
		p, err = resume(*path, *seed, *days)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		p = experiment(*seed, *days)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		log.Fatal(err)
	}
	// Embed only canonical encoding/json output (HTML escaping enabled).
	html := bytes.Replace([]byte(page), []byte("{{.}}"), raw, 1)
	for _, item := range []struct {
		ext  string
		data []byte
	}{{".json", raw}, {".html", html}} {
		f, err := os.OpenFile(*out+item.ext, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			log.Fatal(err)
		}
		if _, err = f.Write(item.data); err != nil {
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
	}
	for _, r := range p {
		fmt.Printf("adaptive=%t %+v\n", r.Adaptive, r.Current())
	}
}
