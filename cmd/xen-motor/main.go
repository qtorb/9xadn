//go:build !js

// Command xen-motor is the service of the Xen #1 for its app (E15, doc 25
// §2): it holds the one journal of the Xen and answers, on a local Unix
// socket, a closed list of orders. It is the only process the app reaches
// that writes the journal, and it writes only the person's answers.
//
//	xen-motor serveix --data DIR [--xen ID] --socket PATH [--client UID] [--sorteig FILE [--empremta FILE]]
//
// Without --xen (the motor of a place), --client is required.
//
// Orders, one JSON object per connection, one JSON answer:
//
//	{"ordre":"vista","dia":N}                           the view of a day (0: today)
//	{"ordre":"resposta","proposta":SEQ,"resposta":"si"} si | no_ara | soroll
//	{"ordre":"fet","proposta":SEQ}                      an encàrrec marked as done
//	{"ordre":"represa"}                                  the Xen reads again after a pausa
//
// There is no other order: no cycle, no source, no pausa, no export, no
// path, no Xen but the one of --xen (BUILDER228). The cycle stays with
// xen-run tick and its timer; both take the lock of the journal to write.
// The socket is the fence: it is made 0660, and only the group of the
// service that serves the app (xen-api) may be in it (E21). With --client,
// the motor also asks the kernel who is at the other end (SO_PEERCRED) and
// answers only that user: with one motor per Xen in the same group, the
// motor of one Xen must not be able to give orders to another (P1).
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/naixement"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

const (
	maxRequest  = 4 << 10 // bytes of one order
	connTimeout = 10 * time.Second
	// exportTimeout is the time to write the answer to exporta, counted
	// from when it is ready. It is big and xen-api passes it on as it comes,
	// at the pace of the browser of its owner, for up to 25 seconds: with
	// connTimeout alone a slow mobile would get a cut file.
	exportTimeout = 30 * time.Second
	maxConns      = 8 // orders served at once
)

const usage = "xen-motor: usage: serveix --data DIR [--xen ID] --socket PATH [--client UID] [--sorteig FILE [--empremta FILE]]"

func main() { os.Exit(run(os.Args[1:], os.Stderr)) }

func run(args []string, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return runCtx(ctx, args, stderr)
}

// runCtx serves until ctx is done.
func runCtx(ctx context.Context, args []string, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "serveix" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fl := flag.NewFlagSet("serveix", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	data := fl.String("data", "", "data folder of the journals")
	xenID := fl.String("xen", "", "XenID")
	sock := fl.String("socket", "", "path of the Unix socket")
	draw := fl.String("sorteig", "", "sorteig.json of the validation")
	digest := fl.String("empremta", "", "its empremta (default: --sorteig + .sha256)")
	client := fl.Int("client", noClient, "the only user ID that may give orders (the one of xen-api); never root")
	bad := fl.Parse(args[1:]) != nil || fl.NArg() != 0 || *data == "" || *sock == "" || (*xenID != "" && !explore.ValidXenID(*xenID)) || (*digest != "" && *draw == "") ||
		(*xenID == "" && *draw != "") // a place has no draw: the draw names its Xen
	// --client, when given, is a user ID from 1 up: -1 is not a way to ask
	// for no check, and root is never the client.
	// Nor is 65534: it is how the kernel shows every user it cannot name,
	// so under PrivateUsers=yes it would mean anyone (B1, doc 33).
	fl.Visit(func(f *flag.Flag) { bad = bad || (f.Name == "client" && (*client < 1 || *client == overflowUID)) })
	if bad {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	// The motor of a place (no --xen) holds the organism of someone who
	// signed up: it never starts answering to whoever reaches the socket.
	// Only the motor of a named Xen, as before the places, may run without
	// --client, with its warning (CTO review of PR 172).
	if *xenID == "" && *client == noClient {
		fmt.Fprintln(stderr, "xen-motor: el motor d'una plaça (sense --xen) no arrenca sense --client")
		return 2
	}
	if *client != noClient && !peerSupported {
		fmt.Fprintln(stderr, "xen-motor: --client: this system cannot say who is at the other end of a socket")
		return 2
	}
	m := &motor{data: *data, xenID: *xenID, draw: *draw, digest: *digest, clock: system.Clock{}}
	// With --xen, the Xen must exist and its draw, if any, must match its
	// empremta before the socket opens. Without it, the motor is the one of
	// a place (B1, doc 33): it starts with the place empty too, and answers
	// sense_organisme until an organism is born in its folder.
	// (Only a place can be empty: with --xen, resolt never fails.)
	if err := m.arrenca(); err != nil {
		fmt.Fprintf(stderr, "xen-motor: %s\n", codeOf(err))
		return 1
	}
	l, err := listen(*sock)
	if err != nil {
		fmt.Fprintf(stderr, "xen-motor: socket: %v\n", err)
		return 1
	}
	go func() { <-ctx.Done(); l.Close() }()
	if *client == noClient {
		fmt.Fprintln(stderr, "xen-motor: sense --client: respon a qualsevol usuari que arribi al socket")
	}
	serve(l, m, *client, stderr)
	os.Remove(*sock)
	return 0
}

// arrenca is the check at start: the organism the motor will serve is read
// once, so a motor does not start over a register it cannot show. It is the
// motor resolt gives that is asked, the one with its Xen named: the motor of
// a place has no --xen, and asking m itself would look for an organism with
// no name and never start over a place that has one (S14 of the independent
// review). An empty place is good: it starts and answers sense_organisme.
func (m *motor) arrenca() error {
	r, err := m.resolt()
	if errors.Is(err, errBuida) {
		return nil
	} else if err != nil {
		return err
	}
	_, err = r.view(0)
	return err
}

// listen opens the socket 0660. A socket left by a dead motor is removed;
// any other file at the path is not touched.
func listen(path string) (net.Listener, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode().Type() != fs.ModeSocket {
			return nil, errors.New("the path exists and is not a socket")
		}
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	old := syscall.Umask(0o117)
	l, err := net.Listen("unix", path)
	syscall.Umask(old)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o660); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

// overflowUID is the user ID the kernel gives for a user that has no name in
// the user namespace of who asks.
const overflowUID = 65534

// noClient is --client not given: the peer is not asked for.
const noClient = -1

// serve answers one order per connection. With client set, a connection of
// any other user gets "forbidden" and its order is never parsed; one line
// goes to the log with its user ID and nothing else.
func serve(l net.Listener, m *motor, client int, log io.Writer) {
	serveAmb(l, m, client, log, peerUID)
}

// serveAmb is serve with the question «who is at the other end» given, so a
// test can play the part of another user.
func serveAmb(l net.Listener, m *motor, client int, log io.Writer, peer func(net.Conn) (int, error)) {
	slots := make(chan struct{}, maxConns)
	// The refused have their own few places: a user that is not the client
	// never takes one of the connections of the client (S16 of the
	// independent review). With those full, a refused one is just closed.
	refusats := make(chan struct{}, maxConns)
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		// Who it is, before anything else: asking the kernel does not wait
		// for the peer.
		if client != noClient {
			if uid, err := peer(c); err != nil || uid != client {
				fmt.Fprintf(log, "xen-motor: client refusat: uid %d\n", uid)
				select {
				case refusats <- struct{}{}:
					go func() {
						defer func() { <-refusats }()
						defer c.Close()
						_ = c.SetDeadline(time.Now().Add(connTimeout))
						// What it sent is thrown away unparsed. It is still
						// taken off the socket: closing with bytes unread
						// would reset the connection and the answer could
						// be lost.
						_, _ = io.Copy(io.Discard, io.LimitReader(c, maxRequest+1))
						_ = json.NewEncoder(c).Encode(Response{Error: "forbidden"})
					}()
				default:
					c.Close()
				}
				continue
			}
		}
		slots <- struct{}{}
		go func() {
			defer func() { <-slots }()
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(connTimeout))
			r := m.handle(bufio.NewReader(io.LimitReader(c, maxRequest+1)))
			if r.Blocks != nil {
				// Only this answer gets more time, and only to be written:
				// the order was already read whole within connTimeout.
				_ = c.SetWriteDeadline(time.Now().Add(exportTimeout))
			}
			_ = json.NewEncoder(c).Encode(r)
		}()
	}
}

// Request is one order.
type Request struct {
	Order    string `json:"ordre"`
	Day      int    `json:"dia,omitempty"`
	Proposal int    `json:"proposta,omitempty"`
	Answer   string `json:"resposta,omitempty"`
	// Repos are the repositories of the order neix, owner/name.
	Repos []string `json:"repos,omitempty"`
}

// Response is the answer to an order: Error is a short code, never a message.
type Response struct {
	OK    bool       `json:"ok"`
	Error string     `json:"error,omitempty"`
	View  *vista.Day `json:"vista,omitempty"`
	// Blocks are the blocks of the organism, byte for byte, for the order
	// exporta: the browser of its owner seals them into a .9x (doc 31, P2).
	Blocks map[string][]byte `json:"blocs,omitempty"`
	// Birth is the answer to the order naixement.
	Birth *Naixement `json:"naixement,omitempty"`
}

// Naixement is where a place of the beta is on its way to an organism (B4
// of doc 33): sense_repos, preparant, a_punt or error. It carries names of
// public repositories and fixed codes, and nothing else.
type Naixement struct {
	Estat string `json:"estat"`
	// Repos are the repositories of the organism (a_punt) or of the
	// request that waits (preparant).
	Repos []string `json:"repos,omitempty"`
	// Repo and Motiu say where the last request failed and why (error).
	Repo  string `json:"repo,omitempty"`
	Motiu string `json:"motiu,omitempty"`
	// NoDisponibles are the repositories the last cycle did not find.
	NoDisponibles []string `json:"no_disponibles,omitempty"`
}

// maxExport is the most the answer to exporta may weigh on the wire: about
// 32 MiB of organism, in base64 and with the names of its blocks. Past it
// the answer is massa_gran, never a cut file (doc 31, P2 point 6). xen-api
// reads up to the same figure. A variable for the tests only.
var maxExport = 44 << 20

type motor struct {
	data, xenID  string
	draw, digest string
	clock        explore.Clock
	placa        bool // found in the folder of a place, not named by --xen
}

// errBuida means the place holds no organism yet; errMassa, that its folder
// holds more than one, which no order may choose between.
var (
	errBuida = errors.New("xen-motor: the place is empty")
	errMassa = errors.New("xen-motor: more than one organism in the folder of a place")
)

// trobaXen returns the XenID of the one organism in the data folder of a
// place: the name of its only folder that is a XenID.
func trobaXen(data string) (string, error) {
	entries, err := os.ReadDir(data)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errBuida
	}
	if err != nil {
		return "", err
	}
	id := ""
	for _, e := range entries {
		if !explore.ValidXenID(e.Name()) {
			continue
		}
		if id != "" {
			return "", errMassa
		}
		id = e.Name()
	}
	if id == "" {
		return "", errBuida
	}
	return id, nil
}

// resolt returns the motor with its Xen named: the one of --xen, or the one
// found now in the folder of the place. Each order asks again, so an
// organism born after the motor started is served without a restart.
func (m *motor) resolt() (*motor, error) {
	if m.xenID != "" {
		return m, nil
	}
	id, err := trobaXen(m.data)
	if err != nil {
		return nil, err
	}
	c := *m
	c.xenID, c.placa = id, true
	return &c, nil
}

func (m *motor) handle(r io.Reader) Response {
	raw, err := io.ReadAll(r)
	if err != nil || len(raw) > maxRequest {
		return Response{Error: "bad_request"}
	}
	var q Request
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&q) != nil || dec.More() {
		return Response{Error: "bad_request"}
	}
	// The two orders of a place that may still be empty.
	switch {
	case q.Order == "neix" && q.Proposal == 0 && q.Day == 0 && q.Answer == "":
		return m.neix(q.Repos)
	case q.Order == "naixement" && q.Proposal == 0 && q.Day == 0 && q.Answer == "" && q.Repos == nil:
		return m.naixement()
	case q.Repos != nil:
		return Response{Error: "bad_request"}
	}
	if m, err = m.resolt(); err != nil {
		return Response{Error: codeOf(err)}
	}
	switch {
	case q.Order == "vista" && q.Proposal == 0 && q.Answer == "" && q.Day >= 0:
		v, err := m.view(q.Day)
		if err != nil {
			return Response{Error: codeOf(err)}
		}
		return Response{OK: true, View: &v}
	case q.Order == "exporta" && q.Proposal == 0 && q.Day == 0 && q.Answer == "":
		b, err := m.export()
		if err != nil {
			return Response{Error: codeOf(err)}
		}
		return Response{OK: true, Blocks: b}
	case q.Order == "resposta" && q.Proposal > 0 && q.Day == 0:
		return m.write(func(j *files.Journal) error { return app.RespondreV2(j, m.clock, m.xenID, q.Proposal, q.Answer) })
	case q.Order == "fet" && q.Proposal > 0 && q.Day == 0 && q.Answer == "":
		return m.write(func(j *files.Journal) error { return app.FetV2(j, m.clock, m.xenID, q.Proposal) })
	case q.Order == "represa" && q.Proposal == 0 && q.Day == 0 && q.Answer == "":
		return m.write(func(j *files.Journal) error { return app.ReprendreV2(j, m.clock, m.xenID) })
	}
	return Response{Error: "bad_request"}
}

// neix leaves the request to be born in the folder of the place, for the
// process of the place that can reach GitHub (the motor cannot, and must
// not). Only a place of the beta takes it: a motor started with --xen is
// the motor of one organism that already is. The names are checked here
// again, whatever xen-api checked.
func (m *motor) neix(repos []string) Response {
	if m.xenID != "" {
		return Response{Error: "refused"}
	}
	canon, err := naixement.Repos(repos)
	if err != nil || !slices.Equal(canon, repos) {
		return Response{Error: "bad_request"}
	}
	switch _, err := trobaXen(m.data); {
	case err == nil:
		return Response{Error: "ja_nascut"}
	case !errors.Is(err, errBuida):
		return Response{Error: "refused"}
	}
	switch err := naixement.Demana(m.data, canon, m.clock.Today()); {
	case errors.Is(err, naixement.ErrPendent):
		return Response{Error: "preparant"}
	case errors.Is(err, naixement.ErrMassaIntents):
		return Response{Error: "massa_intents"}
	case err != nil:
		return Response{Error: "refused"}
	}
	return Response{OK: true}
}

// naixement says where the place is. It reads the folder and nothing else.
func (m *motor) naixement() Response {
	n := Naixement{Estat: "sense_repos"}
	id := m.xenID
	if id == "" {
		var err error
		if id, err = trobaXen(m.data); err != nil && !errors.Is(err, errBuida) {
			return Response{Error: "refused"}
		}
	}
	switch {
	case id != "":
		j, err := files.Open(m.data)
		if err != nil {
			return Response{Error: "refused"}
		}
		defer j.Close()
		src, err := app.FontsV2(j, id)
		if err != nil {
			return Response{Error: codeOf(err)}
		}
		n.Estat = "a_punt"
		for _, s := range src {
			n.Repos = append(n.Repos, strings.TrimPrefix(s, "github:"))
		}
		// What the last cycle did not find, if it is of these repositories.
		if f, err := naixement.LlegeixFonts(m.data); err == nil {
			for _, r := range f.NoDisponibles {
				if slices.Contains(n.Repos, r) {
					n.NoDisponibles = append(n.NoDisponibles, r)
				}
			}
		}
	case naixement.Pendent(m.data):
		n.Estat = "preparant"
		n.Repos, _ = naixement.Solicitud(m.data)
	default:
		if e, err := naixement.LlegeixEstat(m.data); err == nil && e.Motiu != "" {
			n.Estat, n.Repo, n.Motiu = "error", e.Repo, e.Motiu
		}
	}
	return Response{OK: true, Birth: &n}
}

func (m *motor) write(f func(*files.Journal) error) Response {
	j, err := files.Open(m.data)
	if err != nil {
		return Response{Error: "refused"}
	}
	defer j.Close()
	if err := f(j); err != nil {
		return Response{Error: codeOf(err)}
	}
	return Response{OK: true}
}

var (
	errBlind = errors.New("xen-motor: the draw is still blind")
	errBig   = errors.New("xen-motor: the organism is too big to export")
)

// export returns the blocks of the organism as they are on disk. It reads
// only, with the lock held: a cycle in progress is busy, and the copy is
// one moment of the folder. It works paused, and writes no event. Within
// the blind days of a draw it is refused: the register carries the mode of
// each cycle, and its owner must not see it yet (CTO62 bis).
func (m *motor) export() (map[string][]byte, error) {
	j, err := files.Open(m.data)
	if err != nil {
		return nil, err
	}
	defer j.Close()
	if m.draw != "" {
		d, err := readDraw(m.draw, m.digestFile(), m.xenID)
		if err != nil {
			return nil, err
		}
		if m.clock.Today() < d.Start+projectes.DrawDays {
			return nil, errBlind
		}
	}
	// The lock of a cycle: while one writes, the answer is busy; while this
	// reads, no cycle starts.
	unlock, err := j.Lock(m.xenID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	b, err := j.Export(m.xenID)
	if err != nil {
		return nil, err
	}
	n := 64 // the envelope of the answer
	for k, v := range b {
		n += len(k) + base64.StdEncoding.EncodedLen(len(v)) + 6
	}
	if n > maxExport {
		return nil, errBig
	}
	return b, nil
}

// view is the view of a day, blind within the draw by the clock (BUILDER220).
func (m *motor) view(day int) (vista.Day, error) {
	j, err := files.Open(m.data)
	if err != nil {
		return vista.Day{}, err
	}
	defer j.Close()
	t, store, _, err := j.LoadV2(m.xenID)
	if err != nil {
		return vista.Day{}, err
	}
	today := m.clock.Today()
	o := vista.Options{Day: day, Placa: m.placa}
	if o.Day == 0 {
		o.Day = today
	}
	if m.draw != "" {
		d, err := readDraw(m.draw, m.digestFile(), m.xenID)
		if err != nil {
			return vista.Day{}, err
		}
		o.Until = d.Start + projectes.DrawDays
		o.Blind = today < o.Until
	}
	return vista.Build(t, store, o), nil
}

func (m *motor) digestFile() string {
	if m.digest != "" {
		return m.digest
	}
	return m.draw + ".sha256"
}

// readDraw checks the draw against its empremta first, as xen-run does.
func readDraw(draw, digest, xenID string) (projectes.Draw, error) {
	raw, err := readSmall(draw, 4096)
	if err != nil {
		return projectes.Draw{}, projectes.ErrDraw
	}
	sum, err := readSmall(digest, 512)
	if err != nil || projectes.CheckDigest(raw, sum) != nil {
		return projectes.Draw{}, projectes.ErrDigest
	}
	d, err := projectes.ParseDraw(raw)
	if err != nil || d.XenID != xenID {
		return projectes.Draw{}, projectes.ErrDraw
	}
	return d, nil
}

func readSmall(name string, max int64) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(raw)) > max {
		return nil, errors.New("too big")
	}
	return raw, nil
}

func codeOf(err error) string {
	switch {
	case errors.Is(err, app.ErrNoProposal):
		return "no_proposal"
	case errors.Is(err, app.ErrBadAnswer):
		return "bad_answer"
	case errors.Is(err, app.ErrNotPaused):
		return "not_paused"
	case errors.Is(err, explore.ErrBusy):
		return "busy"
	case errors.Is(err, explore.ErrNoXen):
		return "no_xen"
	case errors.Is(err, errBlind):
		return "sorteig_actiu"
	case errors.Is(err, errBig):
		return "massa_gran"
	case errors.Is(err, errBuida):
		return "sense_organisme"
	case errors.Is(err, projectes.ErrDigest):
		return "sorteig_no_coincideix"
	case errors.Is(err, projectes.ErrDraw):
		return "bad_draw"
	}
	return "refused"
}
