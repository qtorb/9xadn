package report

import (
	"bytes"
	"html/template"

	"aadn/internal/domain/aggregate"
)

const htmlTmpl = `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="utf-8">
<title>9xadn Report</title>
<style>
body { font-family: monospace; max-width: 900px; margin: 2em auto; padding: 0 1em; }
table { border-collapse: collapse; margin: 1em 0; }
th, td { border: 1px solid #ccc; padding: 0.4em 0.8em; text-align: left; }
th { background: #f4f4f4; }
.caveat { background: #fff8e1; border-left: 3px solid #f0c000; padding: 0.5em; margin: 1em 0; }
.suppressed { color: #900; font-weight: bold; }
</style>
</head>
<body>
<h1>9xadn Observatory Report</h1>
<p>Generado: {{.GeneratedAt}}</p>
<p>Dataset: {{.DatasetScope}}</p>
<p>Aportaciones aceptadas: {{.ContributionsAccepted}} · excluidas: {{.ContributionsExcluded}} · activas: {{.ContributionsActive}}</p>
<p>Operaciones: {{.ImportsTotal}} · aceptadas {{.ImportsAccepted}} · duplicadas {{.ImportsDuplicate}} · rechazadas {{.ImportsRejected}} (incluidos {{.ImportsConflict}} conflictos)</p>
{{range .Caveats}}<p class="caveat">{{.}}</p>{{end}}
{{if .Suppressed}}<p class="suppressed">Desgloses reservados</p>{{else}}
<p>Observaciones: {{if .TotalObservations}}{{.TotalObservations}}{{end}} {{.Status}}</p>
<h2>Categorías</h2><table><tr><th>Categoría</th><th>Observaciones</th><th>Distribución</th></tr>
{{range .CategoryCounts}}<tr><td>{{.Category}}</td><td>{{.Count}}</td><td>{{.ShareStr}}</td></tr>{{end}}</table>
<h2>Cobertura declarada</h2>{{range .CoverageBreakdown}}<p>{{.Coverage}} · {{.Count}}</p>{{end}}
<h2>Entornos</h2>{{range $env,$n:=.EnvironmentBreakdown}}<p>{{$env}} · {{$n}}</p>{{end}}
<h2>Mes UTC</h2>{{range .PeriodBreakdown}}<p>{{.Period}} · aportaciones {{.Contributions}}{{if .Observations}} · observaciones {{.Observations}}{{end}}</p>{{end}}
{{end}}</body></html>`

func RenderHTML(r aggregate.Report) ([]byte, error) {
	t, e := template.New("report").Parse(htmlTmpl)
	if e != nil {
		return nil, e
	}
	var b bytes.Buffer
	e = t.Execute(&b, r)
	return b.Bytes(), e
}
