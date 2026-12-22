// Package anthropic is a model.Model on the Messages API of Anthropic
// (E16, CTO52): one POST to https://api.anthropic.com/v1/messages per
// explanation, through package porta, which is the only one that touches
// the network. The name of the model is configuration, never code.
package anthropic

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/model/porta"
	"github.com/qtorb/9xadn/model"
)

const (
	Host       = "api.anthropic.com"
	Credential = "anthropic-key" // the systemd credential with the key
	Version    = "2023-06-01"    // anthropic-version
	// MaxTokens bounds one answer. It also pays for the thinking of the
	// models that always think, so it is well above the 600 characters.
	MaxTokens = 4096
)

// Options configure a Client. With Fake, Key must be porta.FakeKey.
type Options struct {
	Key, Model, Fake string
	Wait             time.Duration
}

// Client explains with one model of Anthropic.
type Client struct {
	p          *porta.Client
	key, model string
}

// New makes a client. The name of the model must be given.
func New(o Options) (*Client, error) {
	if model.Name(o.Model) == "" {
		return nil, porta.ErrConfig
	}
	p, err := porta.New(porta.Options{Host: Host, Key: o.Key, Fake: o.Fake, Wait: o.Wait})
	if err != nil {
		return nil, err
	}
	return &Client{p: p, key: o.Key, model: o.Model}, nil
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system"`
	Messages  []message `json:"messages"`
}

type response struct {
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

// Explica implements model.Model.
func (c *Client) Explica(ctx context.Context, e model.Evidence) (model.Answer, error) {
	user, err := model.Prompt(e)
	if err != nil {
		return model.Answer{}, err
	}
	body, err := json.Marshal(request{Model: c.model, MaxTokens: MaxTokens, System: model.System, Messages: []message{{"user", user}}})
	if err != nil {
		return model.Answer{}, model.ErrEvidence
	}
	raw, err := c.p.Post(ctx, map[string]string{"x-api-key": c.key, "anthropic-version": Version}, body)
	if err != nil {
		return model.Answer{}, err
	}
	var r response
	if json.Unmarshal(raw, &r) != nil {
		return model.Answer{}, model.ErrProvider
	}
	switch r.StopReason {
	case "end_turn", "stop_sequence":
	case "refusal":
		return model.Answer{}, model.ErrRefused
	default: // max_tokens, tool_use, pause_turn…: not a whole answer
		return model.Answer{}, model.ErrText
	}
	var b strings.Builder
	for _, blk := range r.Content {
		if blk.Type == "text" { // thinking blocks are not the answer
			b.WriteString(blk.Text)
		}
	}
	text, err := model.Valida(b.String())
	if err != nil {
		return model.Answer{}, err
	}
	return model.Answer{Text: text, Model: model.Name(r.Model)}, nil
}
