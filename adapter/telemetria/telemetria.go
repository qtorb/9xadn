// Package telemetria envia les mètriques d'ús anònimes i opt-in de l'app
// 9xADN a Umami Cloud (v0.04.6: apagades per defecte).
//
// Honest i mínim:
//   - només 5 esdeveniments d'un catàleg tancat (Events);
//   - cada dada és un valor d'una llista tancada (versió, sistema, arquitectura,
//     plantilla de sèrie o "custom", assistent normalitzat, mena d'exportació);
//     qualsevol altre valor es descarta i no surt mai res de l'usuari (noms,
//     missions, rutes, regles ni contingut de memòria);
//   - cap identificador d'instal·lació, de node ni de persona;
//   - apagat per defecte (opt-in): només s'envia si la persona ho ha activat
//     al panell, i mai si DO_NOT_TRACK=1, si XEN_TELEMETRIA=0/false, o si el
//     fitxer de preferència no és un fitxer normal (enllaç simbòlic: Lstat);
//   - enviament en segon pla, amb temps màxim curt i concurrència limitada:
//     mai bloqueja ni fa fallar cap acció; els errors de xarxa es descarten;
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
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	// EndpointUmami és l'única destinació de producció (constant: no es pot
	// canviar per variable d'entorn ni per configuració).
	EndpointUmami = "https://cloud.umami.is/api/send"
	// WebsiteID és el mateix lloc d'Umami que 9xadn.com; l'app es distingeix
	// pel hostname i per les rutes /app/…
	WebsiteID = "8d9db082-c572-4c61-8f29-a3aad32c5979"
	Hostname  = "app.9xadn.com"

	// FitxerPreferencia és el fitxer local (0600) amb la tria de la persona.
	FitxerPreferencia = "telemetria.json"

	TempsMaxim      = 3 * time.Second
	maxConcurrencia = 2
	maxPreferencia  = 4 << 10
)

// Els 5 esdeveniments.
const (
	EventAppStart           = "app_start"
	EventOrganismCreated    = "app_organism_created"
	EventAssistantConnected = "app_assistant_connected"
	EventSyncPaired         = "app_sync_paired"
	EventTemplateExported   = "app_template_exported"
)

// Events és el catàleg tancat, en l'ordre en què es mostra al panell.
var Events = []string{EventAppStart, EventOrganismCreated, EventAssistantConnected, EventSyncPaired, EventTemplateExported}

// ErrPreferenciaNoSegura: el fitxer de preferència existeix però no és un
// fitxer normal, o no es pot llegir. En aquest cas no s'envia res.
var ErrPreferenciaNoSegura = errors.New("telemetria: fitxer de preferència no segur")

// Client envia esdeveniments. El valor zero no envia res.
type Client struct {
	endpoint string
	versio   string
	casa     string
	http     *http.Client
	sem      chan struct{}
	wg       sync.WaitGroup
	// enProves permet enviar només cap a un servidor de prova local.
	enProves bool
}

// Nou crea el client de producció: endpoint fix d'Umami Cloud i preferència
// desada a casa/telemetria.json.
func Nou(casa, versio string) *Client {
	return nou(casa, versio, EndpointUmami, false)
}

// NouAmbEndpoint crea un client que envia a un servidor de prova local i que
// pot enviar durant les proves. Nomes per a proves: el codi de produccio fa
// servir Nou, amb l'endpoint constant.
func NouAmbEndpoint(casa, versio, endpoint string) *Client {
	return nou(casa, versio, endpoint, true)
}

func nou(casa, versio, endpoint string, enProves bool) *Client {
	return &Client{
		endpoint: endpoint,
		versio:   versio,
		casa:     casa,
		http: &http.Client{
			Timeout: TempsMaxim,
			// No se segueix cap redirecció: la destinació és sempre l'endpoint.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		sem:      make(chan struct{}, maxConcurrencia),
		enProves: enProves,
	}
}

// UserAgent és l'identificador estàndard de l'app (Umami descarta peticions
// sense User-Agent o amb el de Go per defecte).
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

// BloquejadaEnv diu si una variable d'entorn desactiva les mètriques.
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

// Preferencia llegeix la tria desada. Sense fitxer: apagada (opt-in).
// Fitxer no normal (enllaç simbòlic), il·legible o mal format: error i, per
// tant, desactivada.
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
		return false, nil
	}
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxPreferencia {
		return false, ErrPreferenciaNoSegura
	}
	f, err := root.Open(FitxerPreferencia)
	if err != nil {
		return false, ErrPreferenciaNoSegura
	}
	defer f.Close()
	// Torna a comprovar el descriptor obert: ha de ser el mateix fitxer normal.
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

// DesaPreferencia desa la tria amb escriptura atòmica i 0600. No substitueix
// mai un enllaç simbòlic ni un fitxer que no sigui normal.
func (c *Client) DesaPreferencia(activa bool) error {
	if c.casa == "" {
		return ErrPreferenciaNoSegura
	}
	root, err := os.OpenRoot(c.casa)
	if err != nil {
		return ErrPreferenciaNoSegura
	}
	defer root.Close()
	if fi, err := root.Lstat(FitxerPreferencia); err == nil && !fi.Mode().IsRegular() {
		return ErrPreferenciaNoSegura
	}
	raw, _ := json.Marshal(preferencia{Activa: &activa})
	raw = append(raw, '\n')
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
	if _, err := f.Write(raw); err != nil {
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
	// Última comprovació just abans de substituir.
	if fi, err := root.Lstat(FitxerPreferencia); err == nil && !fi.Mode().IsRegular() {
		return ErrPreferenciaNoSegura
	}
	if err := root.Rename(tmp, FitxerPreferencia); err != nil {
		return err
	}
	ok = true
	_ = root.Chmod(FitxerPreferencia, 0o600)
	return nil
}

// Estat és el que mostra el panell.
type Estat struct {
	Activa        bool     `json:"activa"`
	BloquejadaEnv bool     `json:"bloquejada_env"`
	Events        []string `json:"events"`
}

// EstatActual retorna l'estat efectiu.
func (c *Client) EstatActual() Estat {
	pref, err := c.Preferencia()
	env := BloquejadaEnv()
	return Estat{Activa: err == nil && pref && !env, BloquejadaEnv: env, Events: append([]string(nil), Events...)}
}

// Activa diu si ara mateix es pot enviar.
func (c *Client) Activa() bool {
	if c == nil || c.endpoint == "" {
		return false
	}
	if testing.Testing() && !c.enProves {
		return false
	}
	return c.EstatActual().Activa
}

func unDe(v string, permesos ...string) (string, bool) {
	for _, p := range permesos {
		if v == p {
			return v, true
		}
	}
	return "", false
}

// dades construeix les dades de l'esdeveniment només amb valors de llistes
// tancades. Torna false si l'esdeveniment no és del catàleg.
func (c *Client) dades(event string, props map[string]string) (map[string]string, bool) {
	d := map[string]string{"version": c.versio, "os": runtime.GOOS}
	switch event {
	case EventAppStart:
		d["arch"] = runtime.GOARCH
	case EventOrganismCreated:
		t, ok := unDe(props["template"], "multi-llm-context", "project-guardian", "personal-sentinel")
		if !ok {
			t = "custom"
		}
		d["template"] = t
	case EventAssistantConnected:
		a, ok := unDe(props["assistant"], "claude-desktop", "grok-build")
		if !ok {
			a = "other"
		}
		d["assistant"] = a
	case EventSyncPaired:
	case EventTemplateExported:
		k, ok := unDe(props["kind"], "template", "organism")
		if !ok {
			k = "template"
		}
		d["kind"] = k
	default:
		return nil, false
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

// Envia registra un esdeveniment en segon pla i torna immediatament. Mai
// retorna error ni bloqueja: si està desactivat, si l'esdeveniment no és del
// catàleg o si ja hi ha massa enviaments en curs, no fa res.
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
		return // massa enviaments en curs: es descarta
	}
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer func() { <-c.sem }()
		defer func() { _ = recover() }()
		// Es torna a comprovar just abans d'enviar: si la persona ho acaba
		// de desactivar, no surt res.
		if !c.Activa() {
			return
		}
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

// Espera buida els enviaments en curs (només per a proves).
func (c *Client) Espera() { c.wg.Wait() }

// EsperaEnviaments espera, com a molt d, que acabin els enviaments en curs.
// Només per a ordres de terminal que acaben just després d'un esdeveniment
// (aparella): sense això el procés moriria abans d'enviar-lo. Mai espera més
// de d ni retorna error.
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
