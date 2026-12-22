// Package socket is the model.Model of xen-run (E16, doc 28 §2.3): it asks
// xen-explica, a separate process, over a local Unix socket. It imports net
// for that socket and nothing else of the network: xen-run still has no
// way to a provider. If nobody listens, the answer is model.ErrOff, and the
// caller goes on without an explanation.
//
// xen-explica is the less trusted side, so its answer is bounded and
// validated again here.
package socket

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"time"

	"github.com/qtorb/9xadn/model"
)

// MaxAnswer bounds one answer of xen-explica, in bytes.
const MaxAnswer = 8 << 10

// MaxWait is the most one explanation may take (doc 28 §2.2).
const MaxWait = 20 * time.Second

// Client asks the xen-explica that listens on Path.
type Client struct {
	Path string
	Wait time.Duration // 0 or more than MaxWait: MaxWait
}

// Explica implements model.Model.
func (c Client) Explica(ctx context.Context, e model.Evidence) (model.Answer, error) {
	e, err := model.Trim(e)
	if err != nil {
		return model.Answer{}, err
	}
	wait := c.Wait
	if wait <= 0 || wait > MaxWait {
		wait = MaxWait
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", c.Path)
	if err != nil {
		return model.Answer{}, model.ErrOff
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	fail := func() (model.Answer, error) {
		if ctx.Err() != nil || time.Now().After(deadline) {
			return model.Answer{}, model.ErrTime
		}
		return model.Answer{}, model.ErrOff
	}
	if err := json.NewEncoder(conn).Encode(model.Request{Evidence: e}); err != nil {
		return fail()
	}
	raw, err := io.ReadAll(io.LimitReader(conn, MaxAnswer+1))
	if err != nil || len(raw) == 0 {
		return fail()
	}
	if len(raw) > MaxAnswer {
		return model.Answer{}, model.ErrText
	}
	var r model.Response
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&r) != nil || d.More() {
		return model.Answer{}, model.ErrProvider
	}
	if r.Error != "" {
		return model.Answer{}, model.FromCode(r.Error)
	}
	text, err := model.Valida(r.Text)
	if err != nil {
		return model.Answer{}, err
	}
	return model.Answer{Text: text, Model: model.Name(r.Model)}, nil
}
