//go:build !js

package main

// v0.04.4 PR 3: metadades de només lectura per al panell. El diff i la
// vista prèvia surten de la càrrega canònica desada i de la nota actual,
// mai del resum en prosa de l'assistent. 9x_accio_estat no rep aquests camps.

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strconv"
)

const maxPreviewFiles = 5

func sha256Curt(s string) string {
	if len(s) <= 12 {
		return s
	}
	return s[:12]
}

func (n *node) afegeixVistaPanellExec(v map[string]any, r *registreExecucio) {
	if v == nil || r == nil {
		return
	}
	v["sha256_curt"] = sha256Curt(r.SHA256)
	if r.Format != "" {
		v["format"] = r.Format
	}
	if r.AccioID != "" {
		v["accio"] = r.AccioID
	}
	switch r.Tipus {
	case tipusAplicaNota:
		if d := n.diffAplicaNota(r); d != nil {
			v["diff"] = d
		}
	case tipusExportaArtef:
		if p := previewExportacio(r); p != nil {
			v["preview"] = p
		}
	}
	n.afegeixCamiExport(v, r)
}

func (n *node) diffAplicaNota(r *registreExecucio) map[string]any {
	var in paramsAplicaNota
	if err := descodificaEstricte(r.Payload, &in); err != nil {
		return nil
	}
	d := map[string]any{
		"clau":     in.Clau,
		"despres":  in.ValorNou,
		"ara":      "",
		"canviada": true,
	}
	p := &portaMCP{n: n, ambit: r.OrganismeID}
	m, err := p.carregaMemoria()
	if err != nil {
		return d
	}
	prev, ok := m.Entrades[in.Clau]
	if !ok {
		return d
	}
	d["ara"] = prev.Valor
	sum := sha256Hex([]byte(prev.Valor))
	d["canviada"] = prev.Versio != in.VersioBase || prev.SHA256 != in.SHA256Base || sum != in.SHA256Base
	return d
}

func previewExportacio(r *registreExecucio) map[string]any {
	out := map[string]any{"format": r.Format, "files_total": 0, "files": []map[string]string{}}
	if r.Format == formatJSONEvidencia {
		var in paramsJSONEv
		if err := descodificaEstricte(r.Payload, &in); err != nil {
			return out
		}
		files, total := previewJSONEvidencia(in)
		out["files_total"] = total
		out["files"] = files
		if in.Titol != "" {
			out["titol"] = in.Titol
		}
		return out
	}
	var in paramsExport
	if err := descodificaEstricte(r.Payload, &in); err != nil {
		return out
	}
	files, _, err := validaFilesExport(r.Format, in.Files)
	if err != nil {
		return out
	}
	rows, total := filesPreviewCSV(r.Format, files)
	out["files_total"] = total
	out["files"] = rows
	return out
}

func filesPreviewCSV(format string, files any) ([]map[string]string, int) {
	switch format {
	case formatAdsNegatives:
		xs := files.([]filaAdsNeg)
		n := min(len(xs), maxPreviewFiles)
		out := make([]map[string]string, 0, n)
		for _, f := range xs[:n] {
			out = append(out, map[string]string{
				"campaign": f.Campaign, "ad_group": f.AdGroup, "keyword": f.Keyword,
				"criterion_type": f.CriterionType, "match_type": f.MatchType,
			})
		}
		return out, len(xs)
	case formatAdsBids:
		xs := files.([]filaAdsBid)
		n := min(len(xs), maxPreviewFiles)
		out := make([]map[string]string, 0, n)
		for _, f := range xs[:n] {
			out = append(out, map[string]string{
				"campaign": f.Campaign, "ad_group": f.AdGroup, "keyword": f.Keyword,
				"match_type": f.MatchType, "max_cpc": f.MaxCPC,
			})
		}
		return out, len(xs)
	case formatSEORedirects:
		xs := files.([]filaRedirect)
		n := min(len(xs), maxPreviewFiles)
		out := make([]map[string]string, 0, n)
		for _, f := range xs[:n] {
			out = append(out, map[string]string{
				"source": f.Source, "target": f.Target, "status_code": strconv.Itoa(f.StatusCode),
			})
		}
		return out, len(xs)
	}
	return []map[string]string{}, 0
}

func previewJSONEvidencia(in paramsJSONEv) ([]map[string]string, int) {
	var v any
	if err := json.Unmarshal(in.Evidencia, &v); err != nil {
		return []map[string]string{}, 0
	}
	switch x := v.(type) {
	case []any:
		n := min(len(x), maxPreviewFiles)
		out := make([]map[string]string, 0, n)
		for i, item := range x[:n] {
			out = append(out, filaJSONPreview(i, item))
		}
		return out, len(x)
	case map[string]any:
		claus := make([]string, 0, len(x))
		for k := range x {
			claus = append(claus, k)
		}
		sort.Strings(claus)
		n := min(len(claus), maxPreviewFiles)
		out := make([]map[string]string, 0, n)
		for _, k := range claus[:n] {
			out = append(out, map[string]string{"camp": k, "valor": textPreviewJSON(x[k])})
		}
		return out, len(claus)
	default:
		return []map[string]string{{"camp": "evidencia", "valor": textPreviewJSON(v)}}, 1
	}
}

func filaJSONPreview(i int, item any) map[string]string {
	if m, ok := item.(map[string]any); ok {
		out := map[string]string{}
		n := 0
		for k, v := range m {
			if n >= 6 {
				break
			}
			out[k] = textPreviewJSON(v)
			n++
		}
		if len(out) > 0 {
			return out
		}
	}
	return map[string]string{"fila": strconv.Itoa(i + 1), "valor": textPreviewJSON(item)}
}

func textPreviewJSON(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		raw, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		s := string(raw)
		if len(s) > 200 {
			return s[:200]
		}
		return s
	}
}

func (n *node) afegeixCamiExport(v map[string]any, r *registreExecucio) {
	if r == nil || r.Resultat == nil {
		return
	}
	if r.Resultat.Clau != "" {
		v["clau"] = r.Resultat.Clau
	}
	if r.Resultat.Fitxer == "" {
		return
	}
	v["fitxer"] = r.Resultat.Fitxer
	abs, err := filepath.Abs(filepath.Join(n.casa, filepath.FromSlash(r.Resultat.Fitxer)))
	if err == nil {
		v["fitxer_complet"] = abs
	}
}
