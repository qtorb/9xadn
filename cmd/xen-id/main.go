//go:build !js

// xen-id is a server; it is not built for the browser (BUILDER218).
// Command xen-id is the account server of v0.1 (E18, docs 20 and 21,
// CTO54): accounts (more than one since P1, doc 31), password, a second
// factor (an authenticator app with ten recovery codes, or, in an account of
// the public sign-up, a code by mail: docs/builder/53), reset, the 7-day
// delayed recovery and a hash-chained security log. It listens on a Unix socket behind Caddy
// (or on 127.0.0.1, in development); its only way out is SMTP.
//
//	xen-id alta     --db F --clau F --correu A          password on stdin; prints the TOTP address and the codes once
//	xen-id serveix  --db F --clau F --origen URL [--escolta unix:PATH|127.0.0.1:PORT] [mail flags]
//	xen-id verifica --db F                              checks the chain of the security log
//	xen-id compte   --db F                              prints the reference of the account, for xen-api --compte
//	xen-id placa    --db F --compte REF --placa NOM     gives an account made with alta its place (B9)
//	xen-id copia    --db F --out F                      a consistent copy while the server runs (E21)
//	xen-id places   --db F                              prints the place of each account, or -, and nothing else of it
//	xen-id feines   --db F                              what the task of the server has to do in the places (B6)
//	xen-id venciments --db F                            the task closes the accounts whose 7 days are over
//	xen-id pausada  --db F --placa bNN                  the task says: the organism of the place is paused
//	xen-id buidada  --db F --placa bNN --rebut F        the task says, with a receipt of root: the folder of the place is empty
//	xen-id obertura --db F --placa bNN --cua-dir D --cua-clau F  records, and tells its owner, that a person opens a journal (B8); who and why on stdin
//	xen-id correu   --cua-dir D --cua-clau F --origen URL [mail flags]  sends the mails that xen-id left in a shared queue
//	xen-id avisa    --servei UNIT --alerta A [mail flags]  mails that a unit failed (E21)
//
// There is no command, and no route, that releases a recovery or shortens
// its wait (doc 20 §10.1.6).
package main

import (
	"bufio"
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/esborrats"
	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/cua"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/adapter/correu/smtp"
	"github.com/qtorb/9xadn/identitat"
)

type rellotge struct{}

func (rellotge) Ara() int64 { return time.Now().Unix() }

type atzar struct{}

func (atzar) Llegeix(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand does not fail on Linux; if it did, nothing safe could go on
	}
	return b
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

const us = "xen-id: alta --db F --clau F --correu A | serveix --db F --clau F --origen URL (--correu-dir D | --smtp-host H --smtp-usuari U --smtp-contrasenya F --de A) [--cua-dir D] [--escolta unix:/run/xen-id/id.sock | 127.0.0.1:8081] [--alerta A] [--fre N] [--altes F --places F] [--esborrats D] | altes obre|tanca|estat --fitxer F | verifica --db F | tanca-sessions --db F --clau F | compte --db F [--correu A] | placa --db F --compte REF --placa NOM | places --db F | feines --db F | venciments --db F | pausada --db F --placa bNN | buidada --db F --placa bNN --rebut F | obertura --db F --placa bNN --cua-dir D --cua-clau F | copia --db F [--compte REF] --out F | correu --cua-dir D --cua-clau F --origen URL (--correu-dir D | --smtp-host H …) | avisa --servei UNITAT --alerta A (--correu-dir D | --smtp-host H --smtp-usuari U --smtp-contrasenya F --de A)"

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, us)
		return 2
	}
	cmd := args[0]
	// altes obre|tanca|estat --fitxer F: the switch of the public sign-ups.
	if cmd == "altes" {
		if len(args) != 4 || args[2] != "--fitxer" || !filepath.IsAbs(args[3]) {
			fmt.Fprintln(stderr, us)
			return 2
		}
		return altes(args[1], args[3], stdout, stderr)
	}
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	db := fl.String("db", "", "SQLite file")
	clau := fl.String("clau", "", "server key file (64 hex), 0400")
	correu := fl.String("correu", "", "address of the account")
	origen := fl.String("origen", "", "the app's exact origin")
	escolta := fl.String("escolta", "127.0.0.1:8081", "unix:PATH (deployment, behind Caddy) or a loopback address (development)")
	cuaDir := fl.String("cua-dir", "", "serveix: folder 0700 where mails wait, sealed, for the worker that sends them")
	dir := fl.String("correu-dir", "", "write mails as files here (tests and development)")
	host := fl.String("smtp-host", "", "SMTP host")
	port := fl.Int("smtp-port", 587, "SMTP port (STARTTLS)")
	usuari := fl.String("smtp-usuari", "", "SMTP user")
	pwFile := fl.String("smtp-contrasenya", "", "file with the SMTP password")
	de := fl.String("de", "", "sender address")
	alerta := fl.String("alerta", "", "address for the brake alert")
	fre := fl.Int("fre", 3, "recovery requests in 24 h that turn the brake on")
	out := fl.String("out", "", "copia: file to write (must not exist)")
	nom := fl.String("servei", "", "avisa: the unit that failed")
	altesF := fl.String("altes", "", "serveix: the file of the switch of public sign-ups (xen-id altes); none: closed")
	compteRef := fl.String("compte", "", "placa: reference of the account (xen-id compte)")
	cuaClau := fl.String("cua-clau", "", "key file of a queue shared with xen-id correu, which sends the mails; never the one of --clau")
	placa := fl.String("placa", "", "placa: the place the account gets, never one of --places; pausada, buidada: the place the task has done")
	placesF := fl.String("places", "", "serveix: the file with the places a sign-up may take, one per line")
	rebut := fl.String("rebut", "", "buidada: the receipt that root left after it saw the place empty")
	esborratsD := fl.String("esborrats", "", "serveix: folder 0700 for the references of erased accounts and the call to the task that empties the places; none: no account can be erased")
	if fl.Parse(args[1:]) != nil || fl.NArg() != 0 || (*db == "") != (cmd == "avisa" || cmd == "correu") {
		fmt.Fprintln(stderr, us)
		return 2
	}
	// correuDe builds the mail of serveix and avisa from the flags.
	correuDe := func(origen string) (identitat.Correu, int) {
		if *dir != "" {
			return fitxer.Nou(*dir), 0
		}
		if *usuari == "" || *pwFile == "" || *de == "" {
			return nil, 2
		}
		pw, err := os.ReadFile(*pwFile)
		if err != nil {
			return nil, falla(stderr, "smtp_contrasenya", err)
		}
		return smtp.Nou(smtp.Config{Host: *host, Port: *port, Usuari: *usuari, Contrasenya: strings.TrimSpace(string(pw)), De: *de, Origen: origen}), 0
	}
	// comparteix opens the queue between two programs (S23). m is the mail
	// that really sends, or nil for who only puts mails in.
	comparteix := func(m identitat.Correu, log func(string)) (*cua.Cua, int) {
		k, err := caixa.DelFitxer(*cuaClau)
		if err != nil {
			return nil, falla(stderr, "cua_clau", err)
		}
		q, err := cua.NovaCompartida(*cuaDir, k, m, log)
		if err != nil {
			return nil, falla(stderr, "cua", err)
		}
		return q, 0
	}
	// With --cua-clau, serveix and avisa have no mail of their own.
	nomesCua := *cuaClau != "" && *cuaDir != "" && *dir == "" && *host == ""
	switch cmd {
	case "copia":
		if *out == "" {
			break
		}
		return copia(*db, *compteRef, *out, stdout, stderr)
	case "places":
		return places(*db, stdout, stderr)
	case "feines":
		return feines(*db, stdout, stderr)
	case "venciments":
		return venciments(*db, stderr)
	case "pausada", "buidada":
		if !identitat.PlacaAlta(*placa) || (cmd == "buidada") != (*rebut != "") {
			break
		}
		return feinaFeta(cmd, *db, *placa, *rebut, stdout, stderr)
	case "obertura":
		if !identitat.PlacaAlta(*placa) || !nomesCua {
			break
		}
		q, codi := comparteix(nil, nil)
		if q == nil {
			return codi
		}
		return obertura(*db, *placa, q, stdin, stdout, stderr)
	case "correu":
		if *cuaDir == "" || *cuaClau == "" || *origen == "" || (*dir == "") == (*host == "") {
			break
		}
		m, codi := correuDe(*origen)
		if m == nil {
			if codi == 2 {
				break
			}
			return codi
		}
		lg := log.New(stderr, "xen-correu ", log.LstdFlags|log.LUTC)
		escriu := func(l string) { lg.Print(l) }
		q, codi := comparteix(&limitAvisos{dins: m, ara: time.Now, log: escriu}, escriu)
		if q == nil {
			return codi
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		lg.Printf("envia els correus de la cua (%d en espera)", q.Pendents())
		q.Treballa(ctx)
		return 0
	case "avisa":
		if *alerta == "" || !nomServei(*nom) || !nomesCua && ((*dir == "") == (*host == "") || *cuaClau != "") {
			break
		}
		var m identitat.Correu
		codi := 0
		if nomesCua {
			q, codi := comparteix(nil, nil)
			if q == nil {
				return codi
			}
			m = q
		} else {
			m, codi = correuDe("")
		}
		if m == nil {
			if codi == 2 {
				break
			}
			return codi
		}
		if err := m.Envia(identitat.Missatge{Plantilla: "avis_servei", A: *alerta, Vars: map[string]string{"servei": *nom}}); err != nil {
			return falla(stderr, "avisa", err)
		}
		return 0
	case "verifica":
		return verifica(*db, stdout, stderr)
	case "compte":
		return compte(*db, *correu, stdout, stderr)
	case "placa":
		// b01–b99 are the places of the public sign-ups (B9): only a sign-up
		// takes one.
		if *compteRef == "" || !nomPlaca(*placa) || identitat.PlacaAlta(*placa) {
			break
		}
		return posaPlaca(*db, *compteRef, *placa, stdout, stderr)
	case "alta":
		if *clau == "" || *correu == "" {
			break
		}
		return alta(*db, *clau, *correu, stdin, stdout, stderr)
	case "tanca-sessions":
		if *clau == "" {
			break
		}
		return tancaSessions(*db, *clau, stdout, stderr)
	case "serveix":
		if *clau == "" || *origen == "" || !nomesCua && ((*dir == "") == (*host == "") || *cuaClau != "") {
			break
		}
		// A real mail server is never talked to inside a request: how long the
		// answer takes would say who has an account (S6, S12). Without the
		// queue the server does not start.
		if *host != "" && *cuaDir == "" {
			fmt.Fprintln(stderr, "xen-id: --smtp-host demana --cua-dir: els correus no s'envien mai dins d'una petició")
			return 2
		}
		var m identitat.Correu
		var codi int
		dirCua := *cuaDir
		if nomesCua {
			q, codi := comparteix(nil, nil)
			if q == nil {
				return codi
			}
			m, dirCua = q, "" // xen-id correu is the one that sends
		} else if m, codi = correuDe(*origen); m == nil {
			if codi == 2 {
				break
			}
			return codi
		}
		cfg := identitat.Config{FreLlindar: *fre, Alerta: *alerta}
		if (*altesF == "") != (*placesF == "") || *altesF != "" && !filepath.IsAbs(*altesF) {
			break
		}
		if *placesF != "" {
			places, err := llegeixPlaces(*placesF)
			if err != nil {
				return falla(stderr, "places", err)
			}
			cfg.Places, cfg.Altes = places, altesFitxer(*altesF)
		}
		return serveix(*db, *clau, *origen, *escolta, dirCua, *esborratsD, m, cfg, stderr)
	}
	fmt.Fprintln(stderr, us)
	return 2
}

// nomServei is a unit name as systemd gives it with %n: no spaces, no
// newlines, nothing that could change the mail.
func nomServei(n string) bool {
	if n == "" || len(n) > 64 {
		return false
	}
	for _, r := range n {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("@._-", r)) {
			return false
		}
	}
	return true
}

// copia writes a consistent copy of the database while xen-id keeps
// serving (E21b). The daily copy encrypts it with age at once.
// With ref, only that account and its own entries of the log go in (S24).
func copia(db, ref, out string, stdout, stderr io.Writer) int {
	c, err := sqlite.Obre(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	if ref != "" {
		err = c.CopiaCompte(out, ref)
	} else {
		err = c.Copia(out)
	}
	if err != nil {
		return falla(stderr, "copia", err)
	}
	fmt.Fprintln(stdout, "còpia feta")
	return 0
}

func falla(stderr io.Writer, codi string, err error) int {
	fmt.Fprintf(stderr, "xen-id: %s: %v\n", codi, err)
	return 1
}

func servei(db, clau string, m identitat.Correu, cfg identitat.Config, e identitat.Esborrats) (*identitat.Servei, *sqlite.Comptes, error) {
	k, err := caixa.DelFitxer(clau)
	if err != nil {
		return nil, nil, err
	}
	c, err := sqlite.Obre(db)
	if err != nil {
		return nil, nil, err
	}
	return identitat.Nou(identitat.Ports{Comptes: c, Correu: m, Caixa: k, Rellotge: rellotge{}, Atzar: atzar{}, Hash: argon2id.Nou(), Comunes: contrasenyes.Nova(), Esborrats: e}, config(cfg)), c, nil
}

// copiesFins is the last day of the beta by which every copy is gone, in the
// privacy policy: 30 March 2027. A request to erase near the end of the beta
// never promises a later day.
var copiesFins = time.Date(2027, 3, 30, 12, 0, 0, 0, time.UTC).Unix()

// config is the configuration every xen-id runs with: the wrong passwords
// of a sign-in are counted by network, not by address (S4).
func config(cfg identitat.Config) identitat.Config {
	cfg.Xarxa = xarxaIntents
	cfg.CopiesFins = copiesFins
	return cfg
}

// xarxaIntents is the network a client counts as: the /48 of an IPv6
// address, which is what one site is given, and the address itself for
// IPv4. It takes what ipDe gives: an IPv4 address or the /64 of an IPv6
// one. What is neither stays as it came.
func xarxaIntents(ip string) string {
	a, err := netip.ParseAddr(ip)
	if p, e := netip.ParsePrefix(ip); err != nil && e == nil {
		a, err = p.Addr(), nil
	}
	if err != nil {
		return ip
	}
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(48)
	return p.String()
}

// alta creates an account. There may be more than one (P1): each address
// has its own, and the sign-up is still this command, on the server, and no
// web page. The password comes on stdin, never as an
// argument (it would show in the process list and the shell history).
func alta(db, clau, correu string, stdin io.Reader, stdout, stderr io.Writer) int {
	s, c, err := servei(db, clau, nil, identitat.Config{}, nil)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	line, err := bufio.NewReader(io.LimitReader(stdin, 1024)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return falla(stderr, "contrasenya", err)
	}
	uri, codis, err := s.Alta(correu, strings.TrimRight(line, "\r\n"))
	var pw identitat.ErrContrasenya
	switch {
	case errors.As(err, &pw):
		fmt.Fprintf(stderr, "xen-id: contrasenya: %s\n", pw.Motiu)
		return 1
	case errors.Is(err, identitat.ErrJaHiHa):
		fmt.Fprintln(stderr, "xen-id: ja_hi_ha: aquesta adreça ja té compte")
		return 1
	case err != nil:
		return falla(stderr, "alta", err)
	}
	ref, err := refDe(c, correu)
	if err != nil {
		return falla(stderr, "compte", err)
	}
	fmt.Fprintf(stdout, "Referència del compte (XEN_COMPTE de xen-api): %s\n\n", ref)
	fmt.Fprintf(stdout, "Compte creat. Es mostra una sola vegada:\n\nTOTP (afegeix-lo a l'app d'autenticació, p. ex. amb `qrencode -t ansiutf8`):\n%s\n\nCodis de recuperació:\n", uri)
	for _, k := range codis {
		fmt.Fprintln(stdout, "  "+k)
	}
	return 0
}

// refDe is the reference of the account of an address.
func refDe(c *sqlite.Comptes, correu string) (string, error) {
	id, err := identitat.NormalitzaCorreu(correu)
	if err != nil {
		return "", err
	}
	k, err := c.Llegeix(id)
	if err != nil {
		return "", errors.New("no hi ha cap compte amb aquesta adreça")
	}
	return k.Ref, nil
}

// refs are the references (Compte.Ref) of the accounts, in order of id.
func refs(c *sqlite.Comptes) ([]string, error) {
	ids, err := c.Ids()
	if err != nil {
		return nil, err
	}
	var r []string
	for _, id := range ids {
		k, err := c.Llegeix(id)
		if err != nil {
			return nil, err
		}
		r = append(r, k.Ref)
	}
	return r, nil
}

// compte prints the reference of each account, one per line, or only the
// one of --correu, and never an address: it is what xen-api needs (--compte) and nothing more (BUILDER259).
func compte(db, correu string, stdout, stderr io.Writer) int {
	c, err := sqlite.Obre(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	if correu != "" {
		ref, err := refDe(c, correu)
		if err != nil {
			return falla(stderr, "compte", err)
		}
		fmt.Fprintln(stdout, ref)
		return 0
	}
	r, err := refs(c)
	if err != nil {
		return falla(stderr, "compte", err)
	}
	for _, k := range r {
		fmt.Fprintln(stdout, k)
	}
	return 0
}

func verifica(db string, stdout, stderr io.Writer) int {
	c, err := sqlite.Obre(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	r, err := c.Registre()
	if err == nil {
		err = identitat.VerificaRegistre(r)
	}
	if err != nil {
		return falla(stderr, "registre", err)
	}
	fmt.Fprintf(stdout, "registre de seguretat sencer: %d entrades\n", len(r))
	return 0
}

func serveix(db, clau, origen, escolta, cuaDir, esborratsDir string, m identitat.Correu, cfg identitat.Config, stderr io.Writer) int {
	l, proxy, err := escoltaA(escolta)
	if err != nil {
		fmt.Fprintf(stderr, "xen-id: escolta: %v\n", err)
		return 2
	}
	defer l.Close()
	if !strings.HasPrefix(origen, "https://") || strings.Count(origen, "/") != 2 {
		fmt.Fprintln(stderr, "xen-id: origen: ha de ser https://host, sense camí")
		return 2
	}
	lg := log.New(stderr, "xen-id ", log.LstdFlags|log.LUTC)
	// With --cua-dir, no request waits for the mail server: mails wait in
	// the folder, sealed with the key of the server, and one worker sends
	// them (S1, S6). Only --correu-dir (tests, development) may go without.
	var q *cua.Cua
	if cuaDir != "" {
		k, err := caixa.DelFitxer(clau)
		if err != nil {
			return falla(stderr, "obre", err)
		}
		if q, err = cua.Nova(cuaDir, k, m, func(l string) { lg.Print(l) }); err != nil {
			return falla(stderr, "cua", err)
		}
		m = q
	} else if _, ok := m.(*cua.Cua); !ok {
		lg.Print("sense --cua-dir: cada correu s'envia dins de la petició que el demana")
	}
	var e identitat.Esborrats
	if esborratsDir != "" {
		// Its folder is made here the first time: xen-id owns the one above.
		if err := os.Mkdir(esborratsDir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return falla(stderr, "esborrats", err)
		}
		if e, err = esborrats.Nova(esborratsDir); err != nil {
			return falla(stderr, "esborrats", err)
		}
	}
	s, c, err := servei(db, clau, m, cfg, e)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	// Before anyone is answered: a restored copy brings nobody back (B6).
	if n, err := s.ReaplicaEsborrats(); err != nil {
		return falla(stderr, "esborrats", err)
	} else if n > 0 {
		lg.Printf("esborrats: %d comptes ja esborrats han tornat amb la base i es tornen a esborrar", n)
	}
	a := novaAPI(s, origen, lg, proxy)
	srv := &http.Server{
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          lg,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if q != nil {
		go q.Treballa(ctx)
	}
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			if err := s.Avisos(); err != nil {
				lg.Printf("avisos: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	go func() {
		<-ctx.Done()
		sc, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sc)
	}()
	lg.Printf("escolta a %s per a %s", escolta, origen)
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return falla(stderr, "escolta", err)
	}
	return 0
}

// novaAPI is the API as the server runs it: with the real clock and the
// least times of answer.
func novaAPI(s *identitat.Servei, origen string, lg *log.Logger, proxy bool) *api {
	return &api{s: s, origen: origen, ara: time.Now, ips: map[string]*comptador{}, log: lg, proxy: proxy, minim: tempsMinim}
}

// tancaSessions is the emergency order: every session of every account is
// closed, and the log says so. It can run with the server up.
func tancaSessions(db, clau string, stdout, stderr io.Writer) int {
	s, c, err := servei(db, clau, nil, identitat.Config{}, nil)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	comptes, sessions, err := s.TancaSessions()
	fmt.Fprintf(stdout, "Sessions tancades: %d, de %d comptes.\n", sessions, comptes)
	if err != nil {
		return falla(stderr, "tanca-sessions", err)
	}
	return 0
}

// posaPlaca gives the account of a reference its place: how the account of
// the administrator, made with alta, reaches the Xen #1 through the closed
// list of xen-api (B9 of doc 33). It says neither the address nor anything
// else of the account. It can be run again.
func posaPlaca(db, ref, placa string, stdout, stderr io.Writer) int {
	if _, err := os.Stat(db); err != nil { // Obre would make an empty one
		return falla(stderr, "obre", errors.New("la base no hi és"))
	}
	c, err := sqlite.Obre(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	s := identitat.Nou(identitat.Ports{Comptes: c, Rellotge: rellotge{}}, identitat.Config{})
	nova, err := s.PosaPlaca(ref, placa)
	if err != nil {
		return falla(stderr, "placa", err)
	}
	if !nova {
		fmt.Fprintf(stdout, "el compte ja tenia la plaça %s\n", placa)
		return 0
	}
	fmt.Fprintf(stdout, "el compte té la plaça %s\n", placa)
	return 0
}

// places prints one line for each account, with its place or "-": what the
// installer needs to know before it touches anything (S22). It says no
// address and no reference.
func places(db string, stdout, stderr io.Writer) int {
	if _, err := os.Stat(db); err != nil {
		return falla(stderr, "obre", errors.New("la base no hi és"))
	}
	c, err := sqlite.Obre(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	ids, err := c.Ids()
	if err != nil {
		return falla(stderr, "places", err)
	}
	for _, id := range ids {
		k, err := c.Llegeix(id)
		if err != nil {
			return falla(stderr, "places", err)
		}
		fmt.Fprintln(stdout, cmp.Or(k.Placa, "-"))
	}
	// A place kept for an account that is no longer there: still not free.
	de, err := c.Places()
	if err != nil {
		return falla(stderr, "places", err)
	}
	for p, id := range de {
		if !slices.Contains(ids, id) {
			fmt.Fprintln(stdout, p)
		}
	}
	return 0
}
