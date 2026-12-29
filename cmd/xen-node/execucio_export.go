//go:build !js

package main

// Exportació local d'artefactes: el harness tria el nom i la ruta.
// CSV: UTF-8 amb BOM, comes, CRLF. Les cel·les que comencen per un
// disparador de fórmula (= + - @ tab CR) es refusen, sense prefixar,
// perquè un prefix corrompria paraules clau i campanyes de Google Ads.

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	formatAdsNegatives  = "google_ads_negatives_csv"
	formatAdsBids       = "google_ads_bid_changes_csv"
	formatSEORedirects  = "seo_redirect_map_csv"
	formatJSONEvidencia = "json_evidencia"
	maxFilesExport      = 200
	maxCelExport        = 256
	maxTitolEvidencia   = 200
	bomUTF8             = "\ufeff"
)

var (
	errFormulaCSV   = errors.New("formula_csv")
	errExportParams = errors.New("parametres")
	codisRedirect   = map[int]bool{301: true, 302: true, 307: true, 308: true, 410: true}
)

type filaAdsNeg struct {
	Campaign      string `json:"campaign"`
	AdGroup       string `json:"ad_group"`
	Keyword       string `json:"keyword"`
	CriterionType string `json:"criterion_type"`
	MatchType     string `json:"match_type"`
}

type filaAdsBid struct {
	Campaign  string `json:"campaign"`
	AdGroup   string `json:"ad_group"`
	Keyword   string `json:"keyword"`
	MatchType string `json:"match_type"`
	MaxCPC    string `json:"max_cpc"`
}

type filaRedirect struct {
	Source     string `json:"source"`
	Target     string `json:"target"`
	StatusCode int    `json:"status_code"`
}

type paramsExport struct {
	Files json.RawMessage `json:"files"`
}

type paramsJSONEv struct {
	Titol     string          `json:"titol"`
	Evidencia json.RawMessage `json:"evidencia"`
}

func disparaFormula(s string) bool {
	if s == "" {
		return false
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return true
	}
	return false
}

func celaCSVValida(s string) bool {
	if !utf8.ValidString(s) || len(s) > maxCelExport {
		return false
	}
	for _, r := range s {
		if r < 0x20 && r != '\t' || r == 0x7f {
			return false
		}
	}
	return !disparaFormula(s)
}

func validaFilesExport(format string, raw json.RawMessage) (any, string, error) {
	switch format {
	case formatAdsNegatives:
		var files []filaAdsNeg
		if err := descodificaEstricte(raw, &files); err != nil || len(files) == 0 || len(files) > maxFilesExport {
			return nil, "", errExportParams
		}
		for _, f := range files {
			for _, c := range []string{f.Campaign, f.AdGroup, f.Keyword, f.CriterionType, f.MatchType} {
				if strings.TrimSpace(c) == "" || !celaCSVValida(c) {
					if disparaFormula(c) {
						return nil, "", errFormulaCSV
					}
					return nil, "", errExportParams
				}
			}
		}
		return files, fmt.Sprintf("Exportarà %d negatives de Google Ads a un CSV local.", len(files)), nil
	case formatAdsBids:
		var files []filaAdsBid
		if err := descodificaEstricte(raw, &files); err != nil || len(files) == 0 || len(files) > maxFilesExport {
			return nil, "", errExportParams
		}
		for _, f := range files {
			for _, c := range []string{f.Campaign, f.AdGroup, f.Keyword, f.MatchType, f.MaxCPC} {
				if strings.TrimSpace(c) == "" || !celaCSVValida(c) {
					if disparaFormula(c) {
						return nil, "", errFormulaCSV
					}
					return nil, "", errExportParams
				}
			}
		}
		return files, fmt.Sprintf("Exportarà %d canvis de puja de Google Ads a un CSV local.", len(files)), nil
	case formatSEORedirects:
		var files []filaRedirect
		if err := descodificaEstricte(raw, &files); err != nil || len(files) == 0 || len(files) > maxFilesExport {
			return nil, "", errExportParams
		}
		for _, f := range files {
			if strings.TrimSpace(f.Source) == "" || !celaCSVValida(f.Source) || !celaCSVValida(f.Target) {
				if disparaFormula(f.Source) || disparaFormula(f.Target) {
					return nil, "", errFormulaCSV
				}
				return nil, "", errExportParams
			}
			if !codisRedirect[f.StatusCode] {
				return nil, "", errExportParams
			}
			if f.StatusCode != 410 && strings.TrimSpace(f.Target) == "" {
				return nil, "", errExportParams
			}
		}
		return files, fmt.Sprintf("Exportarà %d redireccions SEO a un CSV local.", len(files)), nil
	default:
		return nil, "", errExportParams
	}
}

func csvDeFiles(format string, files any) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(bomUTF8)
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	switch format {
	case formatAdsNegatives:
		_ = w.Write([]string{"Campaign", "Ad group", "Keyword", "Criterion Type", "Match type"})
		for _, f := range files.([]filaAdsNeg) {
			_ = w.Write([]string{f.Campaign, f.AdGroup, f.Keyword, f.CriterionType, f.MatchType})
		}
	case formatAdsBids:
		_ = w.Write([]string{"Campaign", "Ad group", "Keyword", "Match type", "Max CPC"})
		for _, f := range files.([]filaAdsBid) {
			_ = w.Write([]string{f.Campaign, f.AdGroup, f.Keyword, f.MatchType, f.MaxCPC})
		}
	case formatSEORedirects:
		_ = w.Write([]string{"source", "target", "status_code"})
		for _, f := range files.([]filaRedirect) {
			_ = w.Write([]string{f.Source, f.Target, strconv.Itoa(f.StatusCode)})
		}
	default:
		return nil, errExportParams
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func nomReservatWindows(s string) bool {
	stem := strings.ToUpper(s)
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	switch stem {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) {
		return stem[3] >= '1' && stem[3] <= '9'
	}
	return false
}

func sanitzaComponentCami(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 0x20 || r == 0x7f:
			b.WriteByte('_')
		case strings.ContainsRune(`<>:"/\|?*`, r):
			b.WriteByte('_')
		case r == unicode.ReplacementChar:
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimRight(b.String(), " .")
	out = strings.TrimSpace(out)
	if out == "" || out == "." || out == ".." {
		out = "_"
	}
	if nomReservatWindows(out) {
		out = "_" + out
	}
	if len(out) > 80 {
		out = out[:80]
		out = strings.TrimRight(out, " .")
		if out == "" {
			out = "_"
		}
	}
	return out
}

func extensioFormat(format string) string {
	if format == formatJSONEvidencia {
		return "json"
	}
	return "csv"
}

func (n *node) escriuExport(orgID, accioID, solicitud, format string, contingut []byte) (string, error) {
	org := sanitzaComponentCami(orgID)
	id := sanitzaComponentCami(accioID)
	req := solicitud
	if len(req) > 8 {
		req = req[:8]
	}
	req = sanitzaComponentCami(req)
	nom := n.ara().UTC().Format("20060102-150405") + "-" + id + "-" + req + "." + extensioFormat(format)
	nom = sanitzaComponentCami(nom)
	relDir := path.Join("exports", org)
	rel := path.Join(relDir, nom)

	root, err := os.OpenRoot(n.casa)
	if err != nil {
		return "", ErrCasaNoValida
	}
	defer root.Close()
	if err := root.Mkdir("exports", 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if err := root.Mkdir(relDir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if fi, err := root.Lstat(rel); err == nil && !fi.Mode().IsRegular() {
		return "", ErrFitxerNoSegur
	}
	tmp := path.Join(relDir, ".tmp-"+nom)
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		tmp = path.Join(relDir, ".tmp-"+nom+"-"+sanitzaComponentCami(solicitud))
		f, err = root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return "", err
		}
	}
	ok := false
	defer func() {
		if !ok {
			_ = root.Remove(tmp)
		}
	}()
	if _, err := f.Write(contingut); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := root.Rename(tmp, rel); err != nil {
		return "", err
	}
	ok = true
	_ = root.Chmod(rel, 0o600)
	if err := restringeixPrivatACL(filepath.Join(n.casa, filepath.FromSlash(rel)), false); err != nil {
		return "", err
	}
	return rel, nil
}
