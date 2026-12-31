//go:build !js

package main

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	terminiHandoffAntic     = 1200 * time.Millisecond
	terminiTancamentSuauOS  = 5 * time.Second
	terminiTancamentForcatOS = 3 * time.Second
	terminiAlliberaPortOS   = 2 * time.Second
)

func fmtPortHex(port int) string {
	return fmt.Sprintf("%04X", port)
}

func identitatProcesPanell(panellURL string) (identitatProces, bool) {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 {
		return identitatProces{}, false
	}
	creat := tempsCreacioProces(pid)
	if creat == 0 {
		return identitatProces{}, false
	}
	return identitatProces{pid: pid, creat: creat}, true
}

func procesIdentitatViu(id identitatProces) bool {
	if id.pid == 0 || id.creat == 0 {
		return false
	}
	return tempsCreacioProces(id.pid) == id.creat
}

func portDePanell(panellURL string) int {
	u, err := url.Parse(panellURL)
	if err != nil {
		return 0
	}
	host := u.Host
	if host == "" {
		host = strings.TrimPrefix(strings.TrimSuffix(panellURL, "/"), "http://")
	}
	_, port, err := net.SplitHostPort(host)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(port)
	if err != nil || n <= 0 || n > 65535 {
		return 0
	}
	return n
}

// tancaProcesAnticSegur intenta aturar a nivell de SO una instància antiga
// (<=0.06.8) quan el handoff HTTP no està disponible o falla. Només actua
// després de verificar loopback, mateix usuari del SO i executable 9xADN.
func tancaProcesAnticSegur(panellURL string) bool {
	if !urlPanellLocal(panellURL) {
		return false
	}
	if !tancaProcesPanellOS(panellURL) {
		return false
	}
	fi := time.Now().Add(terminiAlliberaPortOS)
	for time.Now().Before(fi) {
		if sondaURL(panellURL).URL == "" {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return sondaURL(panellURL).URL == ""
}
