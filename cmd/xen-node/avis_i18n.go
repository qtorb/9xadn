//go:build !js

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// llenguaInstancia retorna la llengua de l'usuari (en per defecte, ca o es)
// a partir de la configuració del node o, si encara no existeix, de l'entorn.
func llenguaInstancia(casa string) string {
	if casa != "" {
		if raw, err := llegeixPrivat(casa, "telemetria-estat.json"); err == nil {
			var e struct {
				Lang string `json:"lang"`
			}
			if json.Unmarshal(raw, &e) == nil {
				switch e.Lang {
				case "ca", "es", "en":
					return e.Lang
				}
			}
		}
	}
	for _, clau := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(clau)))
		if strings.HasPrefix(v, "ca") {
			return "ca"
		}
		if strings.HasPrefix(v, "es") {
			return "es"
		}
		if strings.HasPrefix(v, "en") {
			return "en"
		}
	}
	return "en"
}

// textInstanciaAntiga retorna el missatge, el botó principal i el de cancel·lar
// en la llengua indicada (EN per defecte, CA, ES).
func textInstanciaAntiga(lang string) (missatge, botoTanca, botoCancella string) {
	switch lang {
	case "ca":
		return "Encara hi ha una versió anterior de 9xADN oberta. Pots tancar-la automàticament per continuar.",
			"Tanca el 9xADN anterior i continua",
			"Cancel·la"
	case "es":
		return "Todavía hay una versión anterior de 9xADN abierta. Puedes cerrarla automáticamente para continuar.",
			"Cerrar el 9xADN anterior y continuar",
			"Cancelar"
	default:
		return "An older version of 9xADN is still running. You can close it automatically to continue.",
			"Close previous 9xADN and continue",
			"Cancel"
	}
}

func textInstanciaSubstituida(lang string) string {
	switch lang {
	case "ca":
		return "S'ha tancat la versió anterior de 9xADN i s'obre la nova."
	case "es":
		return "Se ha cerrado la versión anterior de 9xADN y se abre la nueva."
	default:
		return "Closed the previous version of 9xADN and opening the new one."
	}
}

func textPortOcupat(lang string) string {
	switch lang {
	case "ca":
		return "No s'ha pogut alliberar el port local de 9xADN."
	case "es":
		return "No se ha podido liberar el puerto local de 9xADN."
	default:
		return "The local 9xADN port could not be released."
	}
}

func avisInstanciaAntiga(stderr io.Writer, casa string) {
	msg, _, _ := textInstanciaAntiga(llenguaInstancia(casa))
	fmt.Fprintln(stderr, msg)
	mostraAvisNatiu(msg)
}
