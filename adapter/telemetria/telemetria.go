// Package telemetria envia les mètriques d'ús anònimes i opt-out de l'app
// 9xADN a Umami Cloud (v0.04.9).
//
// Honest i mínim:
//   - només 10 esdeveniments d'un catàleg tancat (Events);
//   - cada dada és un valor d'una llista tancada; qualsevol altre valor o
//     clau fa que l'esdeveniment es descarti sencer (mai text lliure, rutes,
//     noms d'organisme ni missatges d'error);
//   - cap identificador d'instal·lació, de node ni de persona;
//   - propietats comunes: version, os, arch, channel, lang;
//   - actiu per defecte (opt-out), però mai si DO_NOT_TRACK=1, si
//     XEN_TELEMETRIA=0/false, si la persona l'ha desactivat al panell o si el
//     fitxer de preferència no és un fitxer normal;
//   - en enviar, desa una còpia local last-telemetry.json (0600) perquè
//     qualsevol persona pugui inspeccionar exactament què ha sortit;
//   - enviament en segon pla; mai bloqueja ni fa fallar cap acció;
//   - mai envia durant les proves (testing.Testing()).
//
// Només biblioteca estàndard.
package telemetria

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	EndpointUmami = "https://cloud.umami.is/api/send"
	WebsiteID     = "8d9db082-c572-4c61-8f29-a3aad32c5979"
	Hostname      = "app.9xadn.com"

	FitxerPreferencia = "telemetria.json"
	FitxerEstat       = "telemetria-estat.json"
	FitxerDarrer      = "last-telemetry.json"
	FitxerIntern      = "telemetry-internal"

	TempsMaxim      = 3 * time.Second
	maxConcurrencia = 2
	maxPreferencia  = 4 << 10
	maxEstat        = 4 << 10
	maxDarrer       = 8 << 10
)

const (
	EventAppFirstRun      = "app_first_run"
	EventAppDay           = "app_day"
	EventOrganismCreated  = "organism_created"
	EventMCPConnectStart  = "mcp_connect_started"
	EventMCPConnected     = "mcp_connected"
	EventMCPConnectFailed = "mcp_connect_failed"
	EventFirstApproval    = "first_approval"
	EventExplorationRun   = "exploration_run"
	EventReplicationDone  = "replication_done"
	EventError            = "error"
)

// Events és el catàleg tancat, en l'ordre en què es mostra al panell.
var Events = []string{
	EventAppFirstRun, EventAppDay, EventOrganismCreated,
	EventMCPConnectStart, EventMCPConnected, EventMCPConnectFailed,
	EventFirstApproval, EventExplorationRun, EventReplicationDone, EventError,
}

var (
	canals     = []string{"github", "winget", "deb", "macos", "dev", "internal"}
	llengues   = []string{"en", "ca", "es"}
	edats      = []string{"0", "1", "2-6", "7-29", "30+"}
	origens    = []string{"template", "scratch"}
	plantilles = []string{"seo", "geo", "google_ads", "digital_defense", "custom", "none"}
	assistents = []string{"claude_desktop", "grok_build"}
	codisMCP   = []string{"config_not_found", "permission_denied", "parse_error", "write_error", "other"}
	sensors    = []string{"wifi_posture", "web_launch_audit", "http_audit"}
	resultats  = []string{"ok", "failed"}
	arees      = []string{"startup", "mcp", "sensor", "replication"}
	codisError = []string{"timeout", "ssrf_blocked", "io_error", "auth_error", "parse_error", "other"}
	comuns     = []string{"version", "os", "arch", "channel", "lang"}
)

var ErrPreferenciaNoSegura = errors.New("telemetria: fitxer de preferència no segur")

type Client struct {
	endpoint string
	versio   string
	casa     string
	http     *http.Client
	sem      chan struct{}
	wg       sync.WaitGroup
	enProves bool
	ara      func() time.Time
	mu       sync.Mutex
}

func Nou(casa, versio string) *Client {
	return nou(casa, versio, EndpointUmami, false)
}

func NouAmbEndpoint(casa, versio, endpoint string) *Client {
	return nou(casa, versio, endpoint, true)
}

func nou(casa, versio, endpoint string, enProves bool) *Client {
	return &Client{
		endpoint: endpoint,
		versio:   versio,
		casa:     casa,
		http: &http.Client{
			Timeout:       TempsMaxim,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		sem:      make(chan struct{}, maxConcurrencia),
		enProves: enProves,
		ara:      time.Now,
	}
}

func (c *Client) UserAgent() string {
	return "9xADN/" + c.versio + " (" + runtime.GOOS + "; " + runtime.GOARCH + ")"
}

func fals(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "0", "false", "no", "off":
		return true
	}
	return false
}

func BloquejadaEnv() bool {
	if strings.TrimSpace(os.Getenv("DO_NOT_TRACK")) == "1" {
		return true
	}
	if v, ok := os.LookupEnv("XEN_TELEMETRIA"); ok && fals(v) {
		return true
	}
	return false
}

type preferencia struct {
	Activa *bool `json:"activa"`
}

type estatLocal struct {
	FirstRunDate  string `json:"first_run_date,omitempty"`
	LastAppDay    string `json:"last_app_day,omitempty"`
	FirstApproval bool   `json:"first_approval,omitempty"`
	Lang          string `json:"lang,omitempty"`
}

func (c *Client) Preferencia() (bool, error) {
	if c.casa == "" {
		return false, ErrPreferenciaNoSegura
	}
	root, err := os.OpenRoot(c.casa)
	if err != nil {
		return false, ErrPreferenciaNoSegura
	}
	defer root.Close()
	fi, err := root.Lstat(FitxerPreferencia)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxPreferencia {
		return false, ErrPreferenciaNoSegura
	}
	f, err := root.Open(FitxerPreferencia)
	if err != nil {
		return false, ErrPreferenciaNoSegura
	}
	defer f.Close()
	if ofi, err := f.Stat(); err != nil || !ofi.Mode().IsRegular() || !os.SameFile(fi, ofi) {
		return false, ErrPreferenciaNoSegura
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxPreferencia+1))
	if err != nil || len(raw) > maxPreferencia {
		return false, ErrPreferenciaNoSegura
	}
	var p preferencia
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil || p.Activa == nil {
		return false, ErrPreferenciaNoSegura
	}
	if _, err := dec.Token(); err != io.EOF {
		return false, ErrPreferenciaNoSegura
	}
	return *p.Activa, nil
}

func (c *Client) DesaPreferencia(activa bool) error {
	if c.casa == "" {
		return ErrPreferenciaNoSegura
	}
	raw, _ := json.Marshal(preferencia{Activa: &activa})
	raw = append(raw, '\n')
	return escriuPrivat(c.casa, FitxerPreferencia, raw)
}

type Estat struct {
	Activa        bool     `json:"activa"`
	BloquejadaEnv bool     `json:"bloquejada_env"`
	Events        []string `json:"events"`
}

func (c *Client) EstatActual() Estat {
	pref, err := c.Preferencia()
	env := BloquejadaEnv()
	return Estat{Activa: err == nil && pref && !env, BloquejadaEnv: env, Events: append([]string(nil), Events...)}
}

func (c *Client) Activa() bool {
	if c == nil || c.endpoint == "" {
		return false
	}
	if testing.Testing() && !c.enProves {
		return false
	}
	return c.EstatActual().Activa
}

func unDe(v string, permesos []string) bool {
	for _, p := range permesos {
		if v == p {
			return true
		}
	}
	return false
}

func (c *Client) canal() string {
	if v := strings.TrimSpace(os.Getenv("XEN_TELEMETRY_CHANNEL")); unDe(v, canals) {
		return v
	}
	if c.casa != "" {
		if fi, err := os.Lstat(filepath.Join(c.casa, FitxerIntern)); err == nil && fi.Mode().IsRegular() {
			return "internal"
		}
	}
	return "dev"
}

func (c *Client) llengua() string {
	e := c.llegeixEstat()
	if unDe(e.Lang, llengues) {
		return e.Lang
	}
	return "en"
}

func (c *Client) comuns() map[string]string {
	return map[string]string{
		"version": c.versio,
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
		"channel": c.canal(),
		"lang":    c.llengua(),
	}
}

// dades construeix les dades només amb valors de llistes tancades. Torna
// false si l'esdeveniment, una clau o un valor no és del catàleg.
func (c *Client) dades(event string, props map[string]string) (map[string]string, bool) {
	if !unDe(event, Events) {
		return nil, false
	}
	d := c.comuns()
	if !unDe(d["channel"], canals) || !unDe(d["lang"], llengues) {
		return nil, false
	}
	permes := map[string][]string{}
	need := func(k string, allow []string) bool {
		permes[k] = allow
		v := ""
		if props != nil {
			v = props[k]
		}
		if !unDe(v, allow) {
			return false
		}
		d[k] = v
		return true
	}
	switch event {
	case EventAppFirstRun, EventFirstApproval:
	case EventAppDay:
		if !need("age", edats) {
			return nil, false
		}
	case EventOrganismCreated:
		if !need("origin", origens) || !need("template", plantilles) {
			return nil, false
		}
	case EventMCPConnectStart, EventMCPConnected:
		if !need("assistant", assistents) {
			return nil, false
		}
	case EventMCPConnectFailed:
		if !need("assistant", assistents) || !need("code", codisMCP) {
			return nil, false
		}
	case EventExplorationRun:
		if !need("sensor", sensors) || !need("result", resultats) {
			return nil, false
		}
	case EventReplicationDone:
		if !need("result", resultats) {
			return nil, false
		}
	case EventError:
		if !need("area", arees) || !need("code", codisError) {
			return nil, false
		}
	}
	if props != nil {
		for k := range props {
			if _, ok := permes[k]; !ok {
				return nil, false
			}
		}
	}
	for k := range d {
		if unDe(k, comuns) {
			continue
		}
		if _, ok := permes[k]; !ok {
			return nil, false
		}
	}
	return d, true
}

type cosUmami struct {
	Type    string       `json:"type"`
	Payload payloadUmami `json:"payload"`
}

type payloadUmami struct {
	Website  string            `json:"website"`
	Hostname string            `json:"hostname"`
	URL      string            `json:"url"`
	Name     string            `json:"name"`
	Data     map[string]string `json:"data"`
}

func (c *Client) Envia(event string, props map[string]string) {
	if !c.Activa() {
		return
	}
	d, ok := c.dades(event, props)
	if !ok {
		return
	}
	raw, err := json.Marshal(cosUmami{Type: "event", Payload: payloadUmami{
		Website: WebsiteID, Hostname: Hostname, URL: "/app/" + event, Name: event, Data: d,
	}})
	if err != nil {
		return
	}
	select {
	case c.sem <- struct{}{}:
	default:
		return
	}
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer func() { <-c.sem }()
		defer func() { _ = recover() }()
		if !c.Activa() {
			return
		}
		_ = escriuPrivat(c.casa, FitxerDarrer, append(append([]byte(nil), raw...), '\n'))
		c.envia(raw)
	}()
}

func (c *Client) envia(raw []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), TempsMaxim)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.UserAgent())
	resp, err := c.http.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	_ = resp.Body.Close()
}

func (c *Client) Espera() { c.wg.Wait() }

func (c *Client) EsperaEnviaments(d time.Duration) {
	if c == nil {
		return
	}
	fet := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(fet)
	}()
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-fet:
	case <-t.C:
	}
}

// DesaLang desa la llengua del panell (en/ca/es) per a les propietats comunes.
func (c *Client) DesaLang(lang string) error {
	if c == nil || !unDe(lang, llengues) {
		return errors.New("telemetria: llengua no vàlida")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.llegeixEstat()
	e.Lang = lang
	return c.desaEstat(e)
}

// Arrenca registra first_run (un cop) i app_day (com a molt un cop per dia).
func (c *Client) Arrenca() {
	if c == nil {
		return
	}
	c.mu.Lock()
	e := c.llegeixEstat()
	avui := c.ara().UTC().Format("2006-01-02")
	primer := e.FirstRunDate == ""
	if primer {
		e.FirstRunDate = avui
	}
	edat := cubEdat(e.FirstRunDate, avui)
	diaNou := e.LastAppDay != avui
	if diaNou {
		e.LastAppDay = avui
	}
	_ = c.desaEstat(e)
	c.mu.Unlock()
	if primer {
		c.Envia(EventAppFirstRun, nil)
	}
	if diaNou {
		c.Envia(EventAppDay, map[string]string{"age": edat})
	}
}

// MarcaPrimeraAprovacio envia first_approval un sol cop.
func (c *Client) MarcaPrimeraAprovacio() {
	if c == nil {
		return
	}
	c.mu.Lock()
	e := c.llegeixEstat()
	if e.FirstApproval {
		c.mu.Unlock()
		return
	}
	e.FirstApproval = true
	_ = c.desaEstat(e)
	c.mu.Unlock()
	c.Envia(EventFirstApproval, nil)
}

func cubEdat(desde, avui string) string {
	a, err1 := time.Parse("2006-01-02", desde)
	b, err2 := time.Parse("2006-01-02", avui)
	if err1 != nil || err2 != nil {
		return "0"
	}
	dies := int(b.Sub(a).Hours() / 24)
	switch {
	case dies <= 0:
		return "0"
	case dies == 1:
		return "1"
	case dies <= 6:
		return "2-6"
	case dies <= 29:
		return "7-29"
	default:
		return "30+"
	}
}

// CubEdat exposa el càlcul de cubs per a les proves.
func CubEdat(desde, avui string) string { return cubEdat(desde, avui) }

func (c *Client) llegeixEstat() estatLocal {
	var e estatLocal
	if c == nil || c.casa == "" {
		return e
	}
	raw, err := llegeixPrivat(c.casa, FitxerEstat, maxEstat)
	if err != nil {
		return e
	}
	_ = json.Unmarshal(raw, &e)
	if e.Lang != "" && !unDe(e.Lang, llengues) {
		e.Lang = "en"
	}
	return e
}

func (c *Client) desaEstat(e estatLocal) error {
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return escriuPrivat(c.casa, FitxerEstat, append(raw, '\n'))
}

func llegeixPrivat(casa, name string, max int) ([]byte, error) {
	root, err := os.OpenRoot(casa)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	fi, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > int64(max) {
		return nil, ErrPreferenciaNoSegura
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if ofi, err := f.Stat(); err != nil || !ofi.Mode().IsRegular() || !os.SameFile(fi, ofi) {
		return nil, ErrPreferenciaNoSegura
	}
	return io.ReadAll(io.LimitReader(f, int64(max)+1))
}

func escriuPrivat(casa, name string, data []byte) error {
	if casa == "" {
		return ErrPreferenciaNoSegura
	}
	root, err := os.OpenRoot(casa)
	if err != nil {
		return ErrPreferenciaNoSegura
	}
	defer root.Close()
	if fi, err := root.Lstat(name); err == nil && !fi.Mode().IsRegular() {
		return ErrPreferenciaNoSegura
	}
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return err
	}
	tmp := ".tmp-telemetria-" + hex.EncodeToString(r[:])
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = root.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if fi, err := root.Lstat(name); err == nil && !fi.Mode().IsRegular() {
		return ErrPreferenciaNoSegura
	}
	if err := root.Rename(tmp, name); err != nil {
		return err
	}
	ok = true
	_ = root.Chmod(name, 0o600)
	return nil
}
