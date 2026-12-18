package aggregate

import (
	"aadn/internal/domain/contribution"
	"fmt"
	"sort"
)

const SmallCohortThreshold = 10

type Report struct {
	Schema       string `json:"schema"`
	GeneratedAt  string `json:"generated_at"`
	DatasetScope string `json:"dataset_scope"`

	ContributionsAccepted int            `json:"contributions_accepted"`
	ContributionsExcluded int            `json:"contributions_excluded"`
	ContributionsActive   int            `json:"contributions_active"`
	Status                string         `json:"status"`
	EnvironmentBreakdown  map[string]int `json:"environment_breakdown,omitempty"`
	TotalObservations     *int           `json:"total_observations"`

	ImportsTotal     int `json:"imports_total"`
	ImportsAccepted  int `json:"imports_accepted"`
	ImportsDuplicate int `json:"contributions_duplicate"`
	ImportsRejected  int `json:"contributions_rejected"`
	ImportsConflict  int `json:"imports_conflict"`

	CategoryCounts    []CategoryShare `json:"category_counts,omitempty"`
	CoverageBreakdown []CoverageShare `json:"coverage_breakdown,omitempty"`
	PeriodBreakdown   []PeriodShare   `json:"period_breakdown,omitempty"`

	Suppressed        bool     `json:"suppressed"`
	SuppressionReason string   `json:"suppression_reason,omitempty"`
	Caveats           []string `json:"caveats"`
}

type CategoryShare struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
	ShareStr string `json:"share_str"`
}

type CoverageShare struct {
	Coverage string `json:"coverage"`
	Count    int    `json:"count"`
}

type PeriodShare struct {
	Period        string `json:"period"`
	Contributions int    `json:"contributions"`
	Observations  *int   `json:"observations"`
}

func Summarize(accepted []contribution.Contribution, excluded map[string]bool, generated string) Report {
	var active []contribution.Contribution
	excludedCount := 0
	for _, c := range accepted {
		if excluded[c.ContributionID] {
			excludedCount++
			continue
		}
		active = append(active, c)
	}

	r := Report{
		Schema:                "aadn-report/1",
		GeneratedAt:           generated,
		DatasetScope:          "Aportaciones activas tras exclusiones. Operaciones de importación contabilizadas por separado.",
		ContributionsAccepted: len(accepted),
		ContributionsExcluded: excludedCount,
		ContributionsActive:   len(active),
		Caveats: []string{
			"Datos procedentes de aportaciones voluntarias; no representan una estimación de la población mundial de agentes.",
			"Un mismo participante puede producir varias contribuciones; contribution_id no equivale a persona o dispositivo único.",
			"Capacidades declaradas no han sido verificadas por el prototipo.",
			"Solo se muestran celdas con al menos diez aportaciones activas distintas. Las categorías cuentan únicamente aportaciones con recuento positivo. Los porcentajes usan todas las observaciones activas.",
			"El umbral de cohorte pequeña reduce la exposición pero no garantiza anonimato matemático.",
		},
	}

	support := map[string]int{}
	env := map[string]int{}
	catCounts := map[string]int{}
	covCounts := map[string]int{}
	periodCounts := map[string]int{}
	periodObs := map[string]int{}
	total := 0

	for _, c := range active {
		env[c.Environment]++
		covCounts[c.Coverage]++
		periodCounts[c.Period]++
		for _, cc := range c.Categories {
			if cc.Count == 0 {
				continue
			}
			support[cc.Category]++
			catCounts[cc.Category] += cc.Count
			total += cc.Count
			periodObs[c.Period] += cc.Count
		}
	}
	if len(active) < SmallCohortThreshold {
		r.Status = "reservado"
	} else if total == 0 {
		r.Status = "sin datos"
	} else {
		r.Status = "datos disponibles"
	}

	if len(active) < SmallCohortThreshold {
		r.Suppressed = true
		r.SuppressionReason = fmt.Sprintf(
			"cohort has %d accepted active contributions (< %d); detailed breakdowns suppressed",
			len(active), SmallCohortThreshold)
		return r
	}

	r.EnvironmentBreakdown = map[string]int{}
	for k, n := range env {
		if n >= SmallCohortThreshold {
			r.EnvironmentBreakdown[k] = n
		}
	}
	// Avoid revealing rare observations by subtraction from totals or percentages.
	safe := true
	for _, n := range support {
		if n < SmallCohortThreshold {
			safe = false
		}
	}
	if safe {
		r.TotalObservations = &total
	} else {
		r.Status = "total y porcentajes reservados"
	}
	var cats []string
	for k := range catCounts {
		cats = append(cats, k)
	}
	sort.Strings(cats)
	for _, c := range cats {
		if support[c] < SmallCohortThreshold {
			continue
		}
		shareStr := "reservado"
		if safe && total > 0 {
			shareStr = fmt.Sprintf("%.1f%% (n=%d)", float64(catCounts[c])/float64(total)*100, total)
		}
		r.CategoryCounts = append(r.CategoryCounts, CategoryShare{
			Category: c, Count: catCounts[c], ShareStr: shareStr,
		})
	}

	var covs []string
	for k := range covCounts {
		covs = append(covs, k)
	}
	sort.Strings(covs)
	for _, c := range covs {
		cs := CoverageShare{Coverage: c, Count: covCounts[c]}
		if covCounts[c] < SmallCohortThreshold {
			continue
		}
		r.CoverageBreakdown = append(r.CoverageBreakdown, cs)
	}

	var periods []string
	for k := range periodCounts {
		periods = append(periods, k)
	}
	sort.Strings(periods)
	for _, p := range periods {
		obs := periodObs[p]
		ps := PeriodShare{Period: p, Contributions: periodCounts[p], Observations: &obs}
		if periodCounts[p] < SmallCohortThreshold {
			continue
		}
		if !safe {
			ps.Observations = nil
		}
		r.PeriodBreakdown = append(r.PeriodBreakdown, ps)
	}

	return r
}
