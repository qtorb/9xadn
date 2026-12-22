// Package mistral is a model.Model on the chat completions API of Mistral
// (E16, CTO52): one POST to https://api.mistral.ai/v1/chat/completions per
// explanation, through package porta, which is the only one that touches
// the network. The name of the model is configuration, never code.
package mistral

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/model/porta"
	"github.com/qtorb/9xadn/model"
)

const (
	Host       = "api.mistral.ai"
	Credential = "mistral-key" // the systemd credential with the key
	// MaxTokens bounds one answer. If the model reasons without being asked
	// to, the reasoning is paid from here too: with less, the answer could
	// come cut (BUILDER272, as approved). The text is still 600 characters.
	MaxTokens = 4096
)

// Options configure a Client. With Fake, Key must be porta.FakeKey.
type Options struct {
	Key, Model, Fake string
	Wait             time.Duration
}

// Client explains with one model of Mistral.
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
	Messages  []message `json:"messages"`
}

type response struct {
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content json.RawMessage `json:"content"` // a string, or a list of chunks
		} `json:"message"`
	} `json:"choices"`
}

// content reads the text of an answer: a string, or the text chunks of a list.
func content(raw json.RawMessage) (string, bool) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s, true
	}
	var chunks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &chunks) != nil {
		return "", false
	}
	var b strings.Builder
	for _, c := range chunks {
		if c.Type == "text" {
			b.WriteString(c.Text)
		}
	}
	return b.String(), true
}

// Explica implements model.Model.
func (c *Client) Explica(ctx context.Context, e model.Evidence) (model.Answer, error) {
	user, err := model.Prompt(e)
	if err != nil {
		return model.Answer{}, err
	}
	body, err := json.Marshal(request{Model: c.model, MaxTokens: MaxTokens, Messages: []message{{"system", model.System}, {"user", user}}})
	if err != nil {
		return model.Answer{}, model.ErrEvidence
	}
	raw, err := c.p.Post(ctx, map[string]string{"Authorization": "Bearer " + c.key}, body)
	if err != nil {
		return model.Answer{}, err
	}
	var r response
	if json.Unmarshal(raw, &r) != nil || len(r.Choices) != 1 {
		return model.Answer{}, model.ErrProvider
	}
	if r.Choices[0].FinishReason != "stop" { // length, tool_calls…: not a whole answer
		return model.Answer{}, model.ErrText
	}
	s, ok := content(r.Choices[0].Message.Content)
	if !ok {
		return model.Answer{}, model.ErrProvider
	}
	text, err := model.Valida(s)
	if err != nil {
		return model.Answer{}, err
	}
	return model.Answer{Text: text, Model: model.Name(r.Model)}, nil
}
