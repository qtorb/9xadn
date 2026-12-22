package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/model/socket"
	"github.com/qtorb/9xadn/model"
	"github.com/qtorb/9xadn/vista"
)

// The explanations of a day (E16, doc 28 §2.3):
//
//	xen-run explica --xen ID --socket PATH [--day N] [--espera D]
//
// It asks xen-explica, over its Unix socket, for one explanation per
// proposal of the cycle of the day, and keeps the ones it gets in
// <data>/<XenID>/explicacions/<AAAA-MM-DD>.json. That file is apart from the
// register: it is not in its hash, in the .9x or in verify, and the register
// is only read here. If xen-explica is off, slow or answers something that
// is not short plain text, there is no explanation for that proposal, the
// app shows the text of the detector as before, and the command still ends
// with code 0. The output says neither the model nor the provider.

// explicacionsDir is the folder of the explanations inside a Xen's folder.
const explicacionsDir = "explicacions"

// maxExplanations bounds the file of one day, in bytes.
const maxExplanations = 64 << 10

// Explanations is the file of one day.
type Explanations struct {
	Version int           `json:"versio"` // 1
	XenID   string        `json:"xen"`
	Date    string        `json:"data"` // AAAA-MM-DD, UTC
	List    []Explanation `json:"explicacions"`
}

// Explanation is the text for one proposal.
type Explanation struct {
	Proposal int    `json:"proposta"` // seq
	Text     string `json:"text"`
}

func explicaV2(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, dataDir, xenID string, day int, m model.Model) int {
	t, store, _, err := j.LoadV2(xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	evs := vista.Evidences(t, store, day)
	file := path.Join(xenID, explicacionsDir, system.Date(day)+".json")
	doc := readExplanations(dataDir, file, xenID, day)
	got := 0
	for _, ev := range evs {
		if ctx.Err() != nil {
			break
		}
		start := time.Now()
		a, err := m.Explica(ctx, ev.Evidence)
		ms := time.Since(start).Milliseconds()
		if err != nil {
			fmt.Fprintf(stdout, "#%d sense explicació (%s) · %d ms\n", ev.Seq, model.Code(err), ms)
			continue
		}
		fmt.Fprintf(stdout, "#%d explicada · %d ms\n", ev.Seq, ms)
		doc.put(ev.Seq, a.Text)
		got++
	}
	if got > 0 {
		if err := writeExplanations(dataDir, file, doc); err != nil {
			return code(stderr, "explicacions_unwritable", "")
		}
	}
	fmt.Fprintf(stdout, "%d propostes, %d explicacions noves\n", len(evs), got)
	return 0
}

func (d *Explanations) put(seq int, text string) {
	for i := range d.List {
		if d.List[i].Proposal == seq {
			d.List[i].Text = text
			return
		}
	}
	d.List = append(d.List, Explanation{seq, text})
}

// readExplanations reads the file of the day, if it is there and valid;
// otherwise it starts an empty one. A text that is no longer valid is dropped.
func readExplanations(dataDir, file, xenID string, day int) *Explanations {
	fresh := &Explanations{Version: 1, XenID: xenID, Date: system.Date(day), List: []Explanation{}}
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return fresh
	}
	defer root.Close()
	fi, err := root.Lstat(file)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxExplanations {
		return fresh
	}
	raw, err := root.ReadFile(file)
	if err != nil {
		return fresh
	}
	var old Explanations
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&old) != nil || old.Version != 1 || old.XenID != xenID || old.Date != fresh.Date {
		return fresh
	}
	for _, x := range old.List {
		if text, err := model.Valida(x.Text); err == nil && x.Proposal > 0 {
			fresh.put(x.Proposal, text)
		}
	}
	return fresh
}

// writeExplanations writes the file through an os.Root on the data folder,
// so nothing is written outside it: a temporary file, then a rename.
func writeExplanations(dataDir, file string, doc *Explanations) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(true)
	enc.SetIndent("", " ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return err
	}
	defer root.Close()
	dir := path.Dir(file)
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if fi, err := root.Lstat(dir); err != nil || !fi.IsDir() {
		return fmt.Errorf("explicacions is not a folder")
	}
	tmp := file + ".tmp"
	_ = root.Remove(tmp)
	if err := root.WriteFile(tmp, b.Bytes(), 0o600); err != nil {
		return err
	}
	if err := root.Rename(tmp, file); err != nil {
		_ = root.Remove(tmp)
		return err
	}
	return nil
}

// socketModel is the Model of explica: xen-explica on its socket.
func socketModel(sock string, wait time.Duration) model.Model {
	return socket.Client{Path: sock, Wait: wait}
}
