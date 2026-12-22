// Package cap is the Model that is no model (E16, CTO52): it explains
// nothing, and the app shows the text of the detector. It is the adapter of
// a Xen whose model is switched off.
package cap

import (
	"context"

	"github.com/qtorb/9xadn/model"
)

// Model never answers.
type Model struct{}

// Explica implements model.Model: always model.ErrCap.
func (Model) Explica(context.Context, model.Evidence) (model.Answer, error) {
	return model.Answer{}, model.ErrCap
}
