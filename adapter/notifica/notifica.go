// Package notifica envia al propietari les sol·licituds d'aprovació remota
// d'un toc del perímetre personal (estil Latte: aprovar, denegar o aturar-ho
// tot). Implementa perimetre.NotificadorAprovacio.
//
// Ntfy publica a un servidor ntfy (o a un webhook compatible) amb net/http i
// uns valors per defecte estrictes:
//   - només HTTPS, excepte una URL de prova explícita a loopback (PermetLoopback);
//   - llista blanca explícita d'amfitrions i cap redirecció;
//   - temps màxim curt i resposta limitada;
//   - perimetre.InspeccionaSecrets sobre tots els camps abans d'enviar res,
//     perquè cap secret no surti mai dins una notificació;
//   - tres botons d'acció (aprova, denega, atura_tot) que obren l'app del
//     propietari amb la sol·licitud i l'acció; la decisió es resol a l'app,
//     mai des del servidor de notificacions.
//
// Registre és una implementació en memòria per a proves i per a l'app local.
// Els errors no porten mai la URL, el testimoni ni el contingut.
package notifica

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/qtorb/9xadn/perimetre"
)

const (
	TempsMaximDefecte = 5 * time.Second
	maxResposta       = 64 << 10
	maxCamp           = perimetre.MaxLongitudText
)

// Errors del notificador.
var (
	ErrURLNoValida    = errors.New("notifica: url no valida")
	ErrNoHTTPS        = errors.New("notifica: nomes https")
	ErrHostNoPermes   = errors.New("notifica: amfitrio fora de la llista blanca")
	ErrSecretDetectat = errors.New("notifica: secret o credencial detectat")
	ErrSolicitud      = errors.New("notifica: solicitud no valida")
	ErrEnviament      = errors.New("notifica: enviament fallit")
	ErrResposta       = errors.New("notifica: resposta no correcta del servidor")
)

// Config és la configuració del notificador ntfy o webhook.
type Config struct {
	URL            string        // https://ntfy.example/tema (o l'URL del webhook)
	HostsPermesos  []string      // llista blanca explícita d'amfitrions (sense port)
	Testimoni      string        // testimoni d'accés opcional (capçalera Authorization), mai al cos
	AppURL         string        // base https de l'app del propietari per als botons; "" = sense botons
	PermetLoopback bool          // permet http només cap a loopback, per a proves
	TempsMaxim     time.Duration // 0 = TempsMaximDefecte
	Client         *http.Client  // opcional; se'n copia el transport i s'hi imposen els límits
}

// Ntfy és el notificador HTTP.
type Ntfy struct {
	desti     *url.URL
	app       string
	testimoni string
	client    *http.Client
}

var _ perimetre.NotificadorAprovacio = (*Ntfy)(nil)

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// validaURL comprova esquema, amfitrió i absència de credencials.
func validaURL(raw string, hosts []string, permetLoopback bool) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return nil, ErrURLNoValida
	}
	host := strings.ToLower(u.Hostname())
	switch u.Scheme {
	case "https":
	case "http":
		if !permetLoopback || !loopback(host) {
			return nil, ErrNoHTTPS
		}
	default:
		return nil, ErrNoHTTPS
	}
	if len(hosts) == 0 {
		return nil, ErrHostNoPermes
	}
	for _, h := range hosts {
		if strings.ToLower(strings.TrimSpace(h)) == host {
			return u, nil
		}
	}
	return nil, ErrHostNoPermes
}

// NouNtfy valida la configuració i prepara el client.
func NouNtfy(c Config) (*Ntfy, error) {
	u, err := validaURL(c.URL, c.HostsPermesos, c.PermetLoopback)
	if err != nil {
		return nil, err
	}
	app := ""
	if c.AppURL != "" {
		a, err := validaURL(c.AppURL, append(append([]string(nil), c.HostsPermesos...), hostOf(c.AppURL)), false)
		if err != nil {
			return nil, err
		}
		app = strings.TrimSuffix(a.String(), "/")
	}
	if strings.ContainsAny(c.Testimoni, "\r\n") {
		return nil, ErrURLNoValida
	}
	var tr http.RoundTripper
	if c.Client != nil {
		tr = c.Client.Transport
	}
	temps := c.TempsMaxim
	if temps <= 0 {
		temps = TempsMaximDefecte
	}
	return &Ntfy{
		desti: u, app: app, testimoni: c.Testimoni,
		client: &http.Client{
			Transport: tr,
			Timeout:   temps,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse // cap redirecció: es tracta com a resposta no correcta
			},
		},
	}, nil
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func campValid(s string) bool {
	if s == "" || len(s) > maxCamp {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// camps torna els camps de la sol·licitud per inspeccionar-los.
func camps(s perimetre.SolicitudAprovacio) map[string]string {
	return map[string]string{
		"id": s.ID, "cuc": s.CucID, "tipus": string(s.Tipus), "desti": s.DestiID,
		"creat": strconv.Itoa(s.CreatDia), "caducitat": strconv.Itoa(s.CaducitatDia),
	}
}

// comprova valida la forma de la sol·licitud i que no porti cap secret.
func comprova(s perimetre.SolicitudAprovacio) error {
	for _, v := range []string{s.ID, s.CucID, string(s.Tipus), s.DestiID} {
		if !campValid(v) {
			return ErrSolicitud
		}
	}
	if err := perimetre.InspeccionaSecrets(camps(s)); err != nil {
		return ErrSecretDetectat
	}
	return nil
}

type accio struct {
	Action string `json:"action"`
	Label  string `json:"label"`
	URL    string `json:"url"`
	Clear  bool   `json:"clear"`
}

type missatge struct {
	Title     string                       `json:"title"`
	Message   string                       `json:"message"`
	Priority  int                          `json:"priority"`
	Tags      []string                     `json:"tags,omitempty"`
	Actions   []accio                      `json:"actions,omitempty"`
	Solicitud perimetre.SolicitudAprovacio `json:"solicitud"`
}

// accions torna els tres botons d'un toc, o cap si no hi ha app configurada.
func (n *Ntfy) accions(s perimetre.SolicitudAprovacio) []accio {
	if n.app == "" {
		return nil
	}
	var out []accio
	for _, a := range []struct{ accio, etiqueta string }{
		{string(perimetre.DecisioAprova), "Aprova"},
		{string(perimetre.DecisioDenega), "Denega"},
		{string(perimetre.DecisioAturaTot), "Atura-ho tot"},
	} {
		q := url.Values{"solicitud": {s.ID}, "accio": {a.accio}}
		out = append(out, accio{Action: "view", Label: a.etiqueta, URL: n.app + "/aprovacio?" + q.Encode(), Clear: true})
	}
	return out
}

// Notifica envia la sol·licitud al propietari.
func (n *Ntfy) Notifica(ctx context.Context, s perimetre.SolicitudAprovacio) error {
	if err := comprova(s); err != nil {
		return err
	}
	body, err := json.Marshal(missatge{
		Title:     "9xadn: aprovació pendent",
		Message:   "El cuc " + s.CucID + " demana " + string(s.Tipus) + " a " + s.DestiID + ". Sol·licitud " + s.ID + ", caduca el dia " + strconv.Itoa(s.CaducitatDia) + ".",
		Priority:  4,
		Tags:      []string{"lock"},
		Actions:   n.accions(s),
		Solicitud: s,
	})
	if err != nil {
		return ErrSolicitud
	}
	// Darrera barrera: el cos sencer no pot contenir cap secret.
	if perimetre.ConteSecret(string(body)) {
		return ErrSecretDetectat
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.desti.String(), bytes.NewReader(body))
	if err != nil {
		return ErrEnviament
	}
	req.Header.Set("Content-Type", "application/json")
	if n.testimoni != "" {
		req.Header.Set("Authorization", "Bearer "+n.testimoni)
	}
	resp, err := n.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrEnviament
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResposta))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return ErrResposta
	}
	return nil
}

// Registre és un notificador en memòria que desa les sol·licituds rebudes.
type Registre struct {
	mu    sync.Mutex
	rebut []perimetre.SolicitudAprovacio
}

var _ perimetre.NotificadorAprovacio = (*Registre)(nil)

// Notifica desa la sol·licitud, amb les mateixes comprovacions que Ntfy.
func (r *Registre) Notifica(ctx context.Context, s perimetre.SolicitudAprovacio) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := comprova(s); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rebut = append(r.rebut, s)
	return nil
}

// Rebudes torna una còpia de les sol·licituds desades.
func (r *Registre) Rebudes() []perimetre.SolicitudAprovacio {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]perimetre.SolicitudAprovacio(nil), r.rebut...)
}
