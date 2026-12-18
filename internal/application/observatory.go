package application

import (
	"aadn/internal/domain/aggregate"
	"aadn/internal/domain/contribution"
	"aadn/internal/errs"
	"time"
)

type State struct {
	Accepted  map[string]contribution.Contribution `json:"accepted"`
	Excluded  map[string]bool                      `json:"excluded"`
	Duplicate int                                  `json:"duplicate"`
	Conflict  int                                  `json:"conflict"`
	Rejected  int                                  `json:"rejected"`
}

type ImportResult struct {
	Accepted  []string `json:"accepted"`
	Duplicate []string `json:"duplicate"`
	Rejected  []string `json:"rejected"`
}
type Repository interface {
	Update(func(*State) error) error
	Read() (*State, error)
}
type Observatory struct {
	Store Repository
	Input func(string) (contribution.Contribution, error)
}

func (o Observatory) ImportFiles(paths []string) (ImportResult, error) {
	var r ImportResult
	err := o.Store.Update(func(s *State) error {
		for _, path := range paths {
			c, e := o.Input(path)
			if e != nil {
				if errs.ExitCode(e) == 3 {
					return e
				}
				s.Rejected++
				reason := "invalid"
				if errs.ExitCode(e) == 4 {
					reason = "incompatible"
				}
				r.Rejected = append(r.Rejected, reason)
				continue
			}
			id := c.ContributionID
			if old, ok := s.Accepted[id]; ok {
				if old.ContentFingerprint() == c.ContentFingerprint() {
					s.Duplicate++
					r.Duplicate = append(r.Duplicate, id)
				} else {
					s.Conflict++
					r.Rejected = append(r.Rejected, "conflict")
				}
			} else {
				s.Accepted[id] = c
				r.Accepted = append(r.Accepted, id)
			}
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	return r, nil
}
func (o Observatory) Exclude(id string) error {
	return o.Store.Update(func(s *State) error {
		if _, ok := s.Accepted[id]; !ok {
			return errs.Invalid("aportación inexistente")
		}
		s.Excluded[id] = true
		return nil
	})
}
func (o Observatory) BuildReport() (aggregate.Report, error) {
	s, e := o.Store.Read()
	if e != nil {
		return aggregate.Report{}, e
	}
	var all []contribution.Contribution
	for _, c := range s.Accepted {
		all = append(all, c)
	}
	r := aggregate.Summarize(all, s.Excluded, time.Now().UTC().Format(time.RFC3339))
	r.ImportsAccepted = len(all)
	r.ImportsDuplicate = s.Duplicate
	r.ImportsConflict = s.Conflict
	r.ImportsRejected = s.Rejected + s.Conflict
	r.ImportsTotal = len(all) + s.Duplicate + r.ImportsRejected
	return r, nil
}
