package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/model/porta"
	"github.com/qtorb/9xadn/model"
)

var ev = model.Evidence{Detector: "ci_vermell/1", Kind: "CI", Node: "gh:sintetic/alfa/run/20", Fields: map[string]string{"workflow": "7"}}

func TestExplica(t *testing.T) {
	var answer string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var q struct {
			Model     string `json:"model"`
			MaxTokens int    `json:"max_tokens"`
			System    string `json:"system"`
			Messages  []struct{ Role, Content string }
		}
		if r.Header.Get("x-api-key") != porta.FakeKey || r.Header.Get("anthropic-version") != Version || json.Unmarshal(body, &q) != nil ||
			q.Model != "model-de-prova" || q.MaxTokens != MaxTokens || q.System != model.System || len(q.Messages) != 1 || q.Messages[0].Role != "user" ||
			!strings.Contains(q.Messages[0].Content, `"detector":"ci_vermell/1"`) {
			w.WriteHeader(400)
			return
		}
		w.Write([]byte(answer))
	}))
	defer s.Close()
	c, err := New(Options{Key: porta.FakeKey, Model: "model-de-prova", Fake: strings.TrimPrefix(s.URL, "http://")})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		body string
		want error
	}{
		"ok":       {`{"model":"model-de-prova-2026","stop_reason":"end_turn","content":[{"type":"thinking","thinking":"secret"},{"type":"text","text":"El CI falla."}]}`, nil},
		"refusal":  {`{"model":"m","stop_reason":"refusal","content":[]}`, model.ErrRefused},
		"cut":      {`{"model":"m","stop_reason":"max_tokens","content":[{"type":"text","text":"El CI"}]}`, model.ErrText},
		"html":     {`{"model":"m","stop_reason":"end_turn","content":[{"type":"text","text":"<b>hola</b>"}]}`, model.ErrText},
		"no text":  {`{"model":"m","stop_reason":"end_turn","content":[{"type":"thinking","thinking":"x"}]}`, model.ErrText},
		"not json": {`hola`, model.ErrProvider},
		"error":    {`{"type":"error","error":{"type":"overloaded_error"}}`, model.ErrText},
	} {
		answer = tc.body
		a, err := c.Explica(context.Background(), ev)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
		if tc.want == nil && (a.Text != "El CI falla." || a.Model != "model-de-prova-2026") {
			t.Errorf("%s: %+v", name, a)
		}
	}
	if _, err := New(Options{Key: "k", Model: ""}); err == nil {
		t.Error("no model name accepted: the name is configuration, with no default")
	}
}
