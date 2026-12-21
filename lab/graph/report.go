package graph

import (
	"fmt"
	"html/template"
	"io"
)

// The report is inert (encàrrec 04, L8): html/template escapes every value,
// there is no script, no external resource and no link. Labels come from the
// fixture and are treated as untrusted text.
var funcs = template.FuncMap{
	"fix": func(v int) string {
		if v < 0 {
			return "—" // no run reaches this step
		}
		return fmt.Sprintf("%d,%03d", v/1000, v%1000)
	},
	"pct": func(v int) string { return fmt.Sprintf("%d,%d %%", v/10, v%10) },
	"yes": func(b bool) string {
		if b {
			return "sí"
		}
		return "no"
	},
	"state": func(b bool) string {
		if b {
			return "passed"
		}
		return "failed"
	},
}

var page = template.Must(template.New("report").Funcs(funcs).Parse(`<!DOCTYPE html>
<html lang="ca"><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>Xen Lab de graf · {{.R.Label}}</title>
<style>body{font:14px/1.4 system-ui,sans-serif;margin:2em;max-width:70em}table{border-collapse:collapse;margin:1em 0}td,th{border:1px solid #999;padding:.2em .5em;text-align:right}th{background:#eee}.tag{font-weight:bold}</style>
</head><body>
<h1>Xen Lab de graf</h1>
<p class="tag">{{.R.Label}} · dades de {{.R.Purpose}} · capacitat tècnica (T), no valor per a persones</p>
<p>Motor {{.R.Engine}} · RulesHash {{.R.RulesHash}} · fixture SHA-256 {{.R.Fixture}} · {{.R.Seeds}} llavors · {{.R.Cycles}} cicles virtuals · pressupost {{.R.Budget}} peticions per cicle · {{.R.Verified}} trajectòries verificades amb Replay i Verificar</p>
<h2>Àncores (fixades abans dels resultats)</h2>
<table><tr><th>QID</th><th>Etiqueta</th></tr>
{{range .R.Anchors}}<tr><td>{{.}}</td><td>{{index $.Labels .}}</td></tr>
{{end}}</table>

<h2>T · Motor contra atzar · {{state .R.T.Passed}}</h2>
<p class="tag">{{.R.Label}} · {{.R.Purpose}} · RulesHash {{.R.RulesHash}}</p>
<p>Criteri (CTO24): troballes i relació, guanya; diversitat, no inferior, amb un marge d'1 grup. Cal en almenys {{.R.T.Need}} de {{.R.Seeds}} llavors. Resultat: {{.R.T.Count}}. Per mètrica: troballes {{.R.T.WinsFindings}}, relació {{.R.T.WinsRelation}}, diversitat no inferior {{.R.T.DivNotInferior}} (guanya {{.R.T.WinsDiv}}). Informatiu, regla anterior («guanya les tres»): {{.R.T.WinsAll}}.</p>
<p>{{.DivDef}} Àncores fora de la diversitat (k &lt; 7): {{.R.T.DivLeftOut}}.</p>
<table><tr><th>Llavor</th><th>Troballes motor</th><th>Troballes atzar</th><th>Relació motor</th><th>Relació atzar</th><th>Diversitat motor</th><th>Diversitat atzar</th><th>k per àncora</th><th>Diversitat no inferior</th><th>Compleix</th><th>Guanya les tres (informatiu)</th></tr>
{{range .R.T.Rows}}<tr><td>{{.Seed}}</td><td>{{pct .Engine.Findings}}</td><td>{{pct .Random.Findings}}</td><td>{{fix .Engine.Relation}}</td><td>{{fix .Random.Relation}}</td><td>{{fix .Engine.Diversity}}</td><td>{{fix .Random.Diversity}}</td><td>{{range $i, $k := .DivK}}{{if $i}} · {{end}}{{$k}}{{end}}</td><td>{{yes .DivNotInferior}}</td><td>{{yes .Pass}}</td><td>{{yes .All}}</td></tr>
{{end}}</table>
<h3>Troballes per cicle (llavors × àncores que troben en aquell cicle)</h3>
<p class="tag">{{.R.Label}} · {{.R.Purpose}} · RulesHash {{.R.RulesHash}}</p>
<table><tr><th>Cicle</th><th>Motor</th><th>Atzar</th></tr>
{{range .R.T.PerCycle}}<tr><td>{{.Cycle}}</td><td>{{.Engine}}</td><td>{{.Random}}</td></tr>
{{end}}</table>
<h3>Profunditat mitjana des de l'àncora, pas a pas dins del cicle (cada cicle comença a l'àncora)</h3>
<p class="tag">{{.R.Label}} · {{.R.Purpose}} · RulesHash {{.R.RulesHash}}</p>
<table><tr><th>Pas</th><th>Motor</th><th>Atzar</th></tr>
{{range .R.T.Curve}}<tr><td>{{.Step}}</td>{{range .Values}}<td>{{fix .}}</td>{{end}}</tr>
{{end}}</table>

<h2>R5 · Divergència per predisposició (E3) · {{state .R.R5.Passed}}</h2>
<p class="tag">{{.R.Label}} · {{.R.Purpose}} · RulesHash {{.R.RulesHash}}</p>
<p>Criteri: el Jaccard Aprofundir–Desviar-se és més petit que el de cada control (mateixa predisposició, llavor i llavor + 1000) en almenys {{.R.R5.Need}} de {{.R.Seeds}} parells. Resultat: {{.R.R5.Count}}.</p>
<table><tr><th>Llavor</th><th>A–B</th><th>A1–A2</th><th>B1–B2</th><th>Compleix</th></tr>
{{range .R.R5.Rows}}<tr><td>{{.Seed}}</td><td>{{fix .AB}}</td><td>{{fix .AA}}</td><td>{{fix .BB}}</td><td>{{yes .Pass}}</td></tr>
{{end}}</table>
<h3>Jaccard d'entitats visitades després de k passos</h3>
<p class="tag">{{.R.Label}} · {{.R.Purpose}} · RulesHash {{.R.RulesHash}}</p>
<table><tr><th>Pas</th><th>A–B</th><th>A1–A2</th><th>B1–B2</th></tr>
{{range .R.R5.Curve}}<tr><td>{{.Step}}</td>{{range .Values}}<td>{{fix .}}</td>{{end}}</tr>
{{end}}</table>
<p>Valors ×1 amb tres decimals. Un criteri que passa sobre un graf sintètic no demostra res sobre Wikidata.</p>
</body></html>
`))

// Report writes the inert HTML report. labels maps an anchor QID to its label.
func Report(w io.Writer, r Results, labels map[string]string) error {
	return page.Execute(w, struct {
		R      Results
		Labels map[string]string
		DivDef string
	}{r, labels, DiversityDef})
}

// twinsPage is the inert report of the twins test (09 §5), with the same rules
// as page.
var twinsPage = template.Must(template.New("twins").Funcs(funcs).Parse(`<!DOCTYPE html>
<html lang="ca"><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>Xen Lab · bessons · {{.Label}}</title>
<style>body{font:14px/1.4 system-ui,sans-serif;margin:2em;max-width:70em}table{border-collapse:collapse;margin:1em 0}td,th{border:1px solid #999;padding:.2em .5em;text-align:right}th{background:#eee}.tag{font-weight:bold}</style>
</head><body>
<h1>Xen Lab · bessons (experiència pròpia)</h1>
<p class="tag">{{.Label}} · capacitat tècnica (T), no valor per a persones</p>
<p>Motor {{.Engine}} · regles v2 {{.RulesHash}} · control {{.ControlHash}} · món normal {{.Normal}} · món erm {{.Barren}} · {{.Seeds}} llavors · {{.Phase}} cicles per fase · pressupost {{.Budget}} · {{.Verified}} trajectòries verificades amb Replay i Verificar</p>

<h2>E1 · Mateix món, mateix registre · {{state .E1.Passed}}</h2>
<p class="tag">{{.Label}} · RulesHash {{.RulesHash}}</p>
<p>{{.E1.Identical}} de {{.E1.Pairs}} parells de bessons al mateix món donen registres idèntics byte a byte.</p>

<h2>E2 · Divergència per experiència · {{state .E2.Passed}}</h2>
<p class="tag">{{.Label}} · RulesHash {{.RulesHash}} · control {{.ControlHash}}</p>
<p>Criteri: Jaccard mitjà A–B a la fase 2 amb experiència ≤ control − 0,150, menor que el control en almenys {{.E2.Need}} llavors, i obertura de B &gt; A en començar la fase 2 en almenys {{.E2.Need}}. Resultat: mitjana {{fix .E2.MeanEvo}} amb experiència i {{fix .E2.MeanCtl}} amb control; menor en {{.E2.Lower}}; obertura de B &gt; A en {{.E2.Opener}}.</p>
<table><tr><th>Llavor</th><th>Jaccard amb experiència</th><th>Jaccard control</th><th>Menor</th><th>Obertura A</th><th>Obertura B</th><th>B &gt; A</th></tr>
{{range .E2.Rows}}<tr><td>{{.Seed}}</td><td>{{fix .Evo}}</td><td>{{fix .Ctl}}</td><td>{{yes .Lower}}</td><td>{{.OpenA}}</td><td>{{.OpenB}}</td><td>{{yes .Opener}}</td></tr>
{{end}}</table>

<h2>E3 · Tot s'explica · {{state .E3.Passed}}</h2>
<p class="tag">{{.Label}} · RulesHash {{.RulesHash}}</p>
<p>{{.E3.Explained}} de {{.E3.Retouched}} decisions de la fase 2 amb pesos diferents de l'ADN tenen una cadena d'ajust vàlida; {{.E3.FromPhase1}} baules tenen el senyal a la fase 1.</p>

<h2>E4 · Fitat i homeostàtic · {{state .E4.Passed}}</h2>
<p class="tag">{{.Label}} · RulesHash {{.RulesHash}}</p>
<p>{{.E4.Cycles}} cicles al món erm: obertura entre {{.E4.MinOpen}} i {{.E4.MaxOpen}}, tenacitat fins a {{.E4.MaxTenac}} (sostre {{.E4.Cap}}); pesos dins del rang: {{yes .E4.WeightsInRange}}. Tornada a la regió normal S (F5b, CTO27) durant {{.E4.ReturnCycles}} cicles per llavor: {{.E4.Windows}} tirades de {{.E4.Cap}}·{{.E4.Rest}} cicles sense senyal que començaven lluny de 0, {{.E4.Violations}} que no hi acaben; llavors amb almenys una tirada completa: {{.E4.WithWindow}} (cal {{.E4.Need}}). Senyals recalculats pel Lab i comparats amb els ajust en {{.E4.SignalsChecked}} cicles.</p>
<table><tr><th>Llavor</th><th>Tirades</th><th>Violacions</th></tr>
{{range .E4.Rows}}<tr><td>{{.Seed}}</td><td>{{.Windows}}</td><td>{{.Violations}}</td></tr>
{{end}}</table>

<h2>E6 · Desfer · {{state .E6.Passed}}</h2>
<p class="tag">{{.Label}} · RulesHash {{.RulesHash}}</p>
<p>Restaura a zero abans de la fase 2: pesos de l'ADN a tot el primer cicle, {{yes .E6.ZeroWeights}}. Restaura al cicle {{.Half}}: tendències iguals a les d'aquell cicle, {{yes .E6.ToCycle}}. Verificar accepta els dos registres: {{yes .E6.Verified}}.</p>
<p>Un criteri que passa sobre un graf sintètic no demostra res sobre Wikidata.</p>
</body></html>
`))

// TwinsReport writes the inert HTML report of the twins test.
func TwinsReport(w io.Writer, r TwinsResults) error {
	return twinsPage.Execute(w, struct {
		TwinsResults
		Half int
	}{r, r.Phase / 2})
}
