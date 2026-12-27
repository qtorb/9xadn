// Package smtp is the Correu port of identitat in production: SMTP with
// STARTTLS required and authentication, to an EU transactional provider
// (doc 20 §4.2). Changing provider is changing configuration. The texts are
// plain and functional (BUILDER210): the links carry the tokens in the
// fragment (#…), so they reach neither a server log nor a Referer.
package smtp

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/qtorb/9xadn/identitat"
)

// Config of the provider. Contrasenya comes from a systemd credential.
type Config struct {
	Host        string
	Port        int
	Usuari      string
	Contrasenya string
	De          string // sender address, on a domain with SPF, DKIM and DMARC
	Origen      string // the app, e.g. https://app.example.org, for the links
}

// Correu implements identitat.Correu.
type Correu struct{ cfg Config }

// Nou builds the adapter.
func Nou(cfg Config) *Correu { return &Correu{cfg: cfg} }

func data(t int64) string { return time.Unix(t, 0).UTC().Format("02/01/2006 15:04 UTC") }

// diaDe is the day of a time in seconds, in UTC.
func diaDe(s string) string {
	t, _ := strconv.ParseInt(s, 10, 64)
	return time.Unix(t, 0).UTC().Format("02/01/2006")
}

// Redacta gives the subject and the body of a mail.
func Redacta(m identitat.Missatge, origen string) (string, string, error) {
	v := m.Vars
	enllac := func(tipus, t string) string { return origen + "/#" + tipus + "=" + t }
	switch m.Plantilla {
	case "avis_contrasenya":
		return "La contrasenya del teu compte ha canviat", "La contrasenya del teu compte de 9xadn ha canviat i s'han tancat totes les sessions.\n\nSi no has estat tu, demana un restabliment ara i revisa el teu correu.\n", nil
	case "avis_2fa":
		return "Canvi en el segon factor del teu compte", "Hi ha hagut un canvi en el segon factor del teu compte de 9xadn (TOTP, codis de recuperació o recuperació diferida).\n\nSi no has estat tu, demana un restabliment ara.\n", nil
	case "avis_codi":
		return "S'ha fet servir un codi de recuperació", "S'ha fet servir un dels teus codis de recuperació per entrar al compte de 9xadn.\n\nSi no has estat tu, canvia la contrasenya i genera codis nous.\n", nil
	case "avis_bloqueig":
		return "Compte bloquejat 15 minuts", "Hi ha hagut 10 intents de contrasenya errònia en una hora. El compte queda bloquejat 15 minuts; després es pot tornar a entrar.\n", nil
	case "avis_segon_factor":
		return "Compte bloquejat 15 minuts", "Hi ha hagut 10 codis de segon factor erronis en una hora, després d'una contrasenya correcta. El compte queda bloquejat 15 minuts.\n\nSi no has estat tu, algú té la teva contrasenya: canvia-la tan aviat com puguis.\n", nil
	case "restabliment":
		return "Restabliment de la contrasenya", "Per posar una contrasenya nova, obre aquest enllaç en els propers 30 minuts. Et demanarà també el codi de l'app d'autenticació o un codi de recuperació:\n\n" + enllac("restabliment", v["testimoni"]) + "\n\nSi no ho has demanat tu, no cal que facis res.\n", nil
	// The three mails of an account without an authenticator app
	// (docs/builder/53). The code is in no subject: a subject shows on a
	// locked screen.
	case "restabliment_correu":
		return "Posa una contrasenya nova", "Per posar una contrasenya nova al teu compte de 9xADN, obre aquest enllaç en els propers 30 minuts:\n\n" + enllac("contrasenya", v["testimoni"]) + "\n\nEs tancaran totes les sessions, i després podràs entrar amb la contrasenya nova.\n\nSi no ho has demanat tu, no obris l'enllaç ni el passis a ningú: qui el tingui pot entrar al teu compte.\n", nil
	case "codi_entrada":
		return "El teu codi per entrar a 9xADN", v["codi"] + " és el teu codi.\n\nEscriu-lo a la pantalla de 9xADN on estàs entrant. Val 10 minuts.\n\nNo et demanarem mai aquest codi per correu, per telèfon ni per missatge. No el donis a ningú.\n\nSi no estàs entrant tu, algú té la teva contrasenya: posa'n una de nova des de l'entrada, amb «Has oblidat la contrasenya?».\n", nil
	case "codi_totp":
		return "El teu codi per activar l'app d'autenticació", v["codi"] + " és el teu codi.\n\nEscriu-lo a la pantalla de 9xADN on estàs activant l'app d'autenticació. Val 10 minuts i només serveix per a això.\n\nNo et demanarem mai aquest codi per correu, per telèfon ni per missatge. No el donis a ningú.\n\nSi no ho has demanat tu, algú ha entrat al teu compte: posa una contrasenya nova des de l'entrada, i es tancaran totes les sessions.\n", nil
	case "recuperacio_avis":
		dia, _ := strconv.ParseInt(v["fi"], 10, 64)
		return "Algú ha demanat recuperar el teu compte", "Algú ha demanat recuperar el teu compte de 9xadn sense contrasenya ni segon factor (avís del dia " + v["dia"] + " de " + v["dies"] + "). Si ningú no ho atura, es podrà completar a partir del " + data(dia) + ".\n\nSi no has estat tu, atura-ho ara:\n\n" + enllac("atura", v["atura"]) + "\n\nTambé ho atura entrar al compte des de qualsevol sessió.\n", nil
	case "recuperacio_final":
		return "Confirma la recuperació del teu compte", "L'espera de la recuperació del teu compte de 9xadn ha acabat. Per posar una contrasenya i un segon factor nous, obre aquest enllaç en els propers 7 dies:\n\n" + enllac("confirma", v["confirma"]) + "\n\nSi no has estat tu, atura-ho:\n\n" + enllac("atura", v["atura"]) + "\n", nil
	case "recuperacio_aturada":
		return "Recuperació aturada", "S'ha aturat la recuperació del teu compte de 9xadn.\n", nil
	case "recuperacio_limit":
		return "Massa sol·licituds de recuperació", "S'han demanat 3 recuperacions del teu compte de 9xadn en 30 dies. Durant 30 dies no se'n podrà demanar cap més.\n", nil
	case "recuperacio_alliberada":
		return "Compte recuperat", "El teu compte de 9xadn s'ha recuperat: contrasenya, segon factor i codis nous, i s'han tancat totes les sessions.\n\nSi no has estat tu, escriu a l'administrador ara.\n", nil
	case "avis_servei":
		return "Avís del servidor: " + v["servei"] + " ha fallat", "El servei " + v["servei"] + " ha fallat al servidor del Xen.\n\nMira'n el registre amb: journalctl -u " + v["servei"] + " -n 100\n", nil
	case "alta_codi":
		// Texts of delivery 15 of Marca (proposed), in the language of the
		// page that asked. The code is in the body and in the subject of no
		// mail: a subject shows on a locked screen.
		switch v["l"] {
		case "es":
			return "Tu código de 9xADN", v["codi"] + " es tu código.\n\nEscríbelo en la pantalla de 9xADN donde te estás apuntando. Vale 15 minutos.\n\nSi no lo has pedido tú, no tienes que hacer nada.\n", nil
		case "en":
			return "Your 9xADN code", v["codi"] + " is your code.\n\nEnter it on the 9xADN screen where you're signing up. It's valid for 15 minutes.\n\nIf you didn't ask for this, there's nothing to do.\n", nil
		}
		return "El teu codi de 9xADN", v["codi"] + " és el teu codi.\n\nEscriu-lo a la pantalla de 9xADN on t'estàs apuntant. Val 15 minuts.\n\nSi no ho has demanat tu, no cal que facis res.\n", nil
	case "alta_ja_hi_ha":
		switch v["l"] {
		case "es":
			return "Ya tienes una cuenta en 9xADN", "Ya tienes una cuenta en 9xADN.\n\nAlguien ha intentado crear una cuenta con esta dirección. Si has sido tú, entra como siempre. Si no recuerdas la contraseña, pon una nueva desde la entrada.\n\nSi no has sido tú, no tienes que hacer nada.\n", nil
		case "en":
			return "You already have a 9xADN account", "You already have a 9xADN account.\n\nSomeone tried to create an account with this address. If it was you, sign in as usual. If you don't remember your password, set a new one from the sign-in screen.\n\nIf it wasn't you, there's nothing to do.\n", nil
		}
		return "Ja tens un compte a 9xADN", "Ja tens un compte a 9xADN.\n\nAlgú ha provat de crear un compte amb aquesta adreça. Si has estat tu, entra com sempre. Si no recordes la contrasenya, posa'n una de nova des de l'entrada.\n\nSi no has estat tu, no cal que facis res.\n", nil
	case "avis_altes":
		return "Altes tancades fins a l'hora següent", "S'han enviat " + v["correus"] + " correus d'alta en aquesta hora i les altes s'han tancat soles fins a l'hora següent.\n\nDarrere hi ha " + v["ips"] + " adreces IP de " + v["xarxes"] + " xarxes (/48 per a l'IPv6).\n\nPer deixar-les tancades: xen-id altes tanca\n", nil
	case "avis_codis":
		return "Entrades aturades fins a l'hora següent", "S'han enviat " + v["codis"] + " codis d'entrada en aquesta hora, el màxim entre tots els comptes. Fins a l'hora següent no se n'envia cap més: qui no fa servir una app d'autenticació no podrà entrar. Les sessions obertes, les altes i els correus de contrasenya nova continuen.\n\nSi no ho esperaves, mira el registre: journalctl -u xen-id -n 100\n", nil
	case "avis_places":
		return "Places ocupades: " + v["ocupades"] + " de " + v["places"], "Ja hi ha " + v["ocupades"] + " places ocupades de " + v["places"] + ".\n\nPer tancar les altes: xen-id altes tanca\n", nil
	// Texts of delivery 13 of Marca (B6 and S17). The dates come from the
	// server, never from a fixed text.
	case "esborrat_demanat":
		d := diaDe(v["fi"])
		return "El teu compte s'esborrarà el " + d, "El teu organisme s'atura ara. El " + d + " l'esborrarem del servidor, amb el compte.\n\nFins llavors pots entrar per baixar-lo o per aturar l'esborrat.\n\nSi no ho has demanat tu, atura-ho ara:\n\n" + enllac("esborrat", v["testimoni"]) + "\n", nil
	case "esborrat_aturat":
		return "Hem aturat l'esborrat", "El teu compte i el teu organisme no s'esborraran. L'organisme està en pausa fins que el tornis a posar en marxa.\n\nSi no havies demanat esborrar-lo, canvia la contrasenya ara.\n", nil
	case "esborrat_fet":
		return "Hem esborrat el teu organisme", "Hem esborrat del servidor el teu organisme, el seu registre i el compte. Les còpies xifrades caduquen com a molt tard el " + diaDe(v["copies"]) + ".\n\nDesprés d'aquest correu esborrem també la teva adreça. Només queda el registre de seguretat: 90 dies, i fins a 14 més dins d'una còpia xifrada. Hi ha l'adreça IP, no el teu correu.\n\nEls fitxers que et vas baixar són teus.\n", nil
	case "avis_esborrat": // to the administrator
		return "Un correu per aturar un esborrat no surt", "Fa un dia que espera a la cua el correu que avisa el titular del compte " + v["compte"] + " que s'ha demanat esborrar-lo. Es continua provant.\n\nEl compte s'esborra el " + diaDe(v["fi"]) + ", i sense el correu el titular pot no saber-ho. Mira xen-correu.service.\n", nil
	case "avis_exportacio":
		t, _ := strconv.ParseInt(v["quan"], 10, 64)
		return "S'ha demanat una còpia del teu organisme", "El " + data(t) + " s'ha demanat des del teu compte un fitxer amb el teu organisme. Si en les properes 24 hores se'n demanen més, no t'enviarem cap altre correu.\n\nSi has estat tu, no cal que facis res. Si no, canvia la contrasenya ara: es tancaran totes les sessions.\n", nil
	case "obertura": // B8 (MARCA40). It never says what the journal holds.
		t, _ := strconv.ParseInt(v["quan"], 10, 64)
		qui, motiu := v["qui"], "per arreglar una avaria."
		if v["agent"] != "" {
			qui = "un agent d'IA, a petició de " + qui
		}
		if v["motiu"] == identitat.MotiuPeticio {
			motiu = "perquè ens ho vas demanar."
		}
		return "Hem obert el teu registre", "Una persona de 9xADN ha obert el registre del teu organisme.\n\nQui: " + qui + "\nQuan: " + data(t) + "\nPer què: " + motiu + " " + v["nota"] + "\n\nSi tens dubtes, escriu a hola@9xadn.com.\n", nil
	case "fre_global":
		return "Fre global de recuperacions activat", "Avui hi ha hagut més sol·licituds de recuperació en diferit del normal. Les noves esperen 14 dies en lloc de 7.\n", nil
	}
	return "", "", fmt.Errorf("correu: plantilla desconeguda %q", m.Plantilla)
}

// Missatge builds the RFC 5322 message.
func (c *Correu) Missatge(m identitat.Missatge) ([]byte, error) {
	if _, err := identitat.NormalitzaCorreu(m.A); err != nil {
		return nil, err
	}
	assumpte, cos, err := Redacta(m, c.cfg.Origen)
	if err != nil {
		return nil, err
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	dom := c.cfg.De[strings.LastIndexByte(c.cfg.De, '@')+1:]
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n",
		c.cfg.De, m.A, mime.QEncoding.Encode("UTF-8", assumpte), time.Now().UTC().Format(time.RFC1123Z), hex.EncodeToString(id), dom)
	w := quotedprintable.NewWriter(&b)
	if _, err := w.Write([]byte(strings.ReplaceAll(cos, "\n", "\r\n"))); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// configTLS asks for TLS 1.3 and accepts 1.2 only with forward secrecy and
// authenticated encryption: OVHcloud's mail servers do not offer 1.3
// (checked from the VPS, 23/12/2026). The certificate and the name are always
// verified, and a server without TLS gets no password.
func configTLS(host string) *tls.Config {
	return &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
		// Only for TLS 1.2: the suites of 1.3 are fixed and all good.
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
		},
	}
}

func (c *Correu) Envia(m identitat.Missatge) error {
	msg, err := c.Missatge(m)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(c.cfg.Host, strconv.Itoa(c.cfg.Port))
	conn, err := net.DialTimeout("tcp", addr, 20*time.Second)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(60 * time.Second))
	cl, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer cl.Close()
	if ok, _ := cl.Extension("STARTTLS"); !ok {
		return fmt.Errorf("correu: %s no ofereix STARTTLS", c.cfg.Host)
	}
	if err := cl.StartTLS(configTLS(c.cfg.Host)); err != nil {
		return err
	}
	if err := cl.Auth(smtp.PlainAuth("", c.cfg.Usuari, c.cfg.Contrasenya, c.cfg.Host)); err != nil {
		return fmt.Errorf("correu: autenticació refusada")
	}
	if err := cl.Mail(c.cfg.De); err != nil {
		return err
	}
	if err := cl.Rcpt(m.A); err != nil {
		return err
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return cl.Quit()
}
