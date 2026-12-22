package mistral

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

var ev = model.Evidence{Detector: "pr_aturada/1", Kind: "PR", Node: "gh:sintetic/alfa/pr/5", Fields: map[string]string{"updated_day": "20800"}}

func TestExplica(t *testing.T) {
	var answer string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var q struct {
			Model     string `json:"model"`
			MaxTokens int    `json:"max_tokens"`
			Messages  []struct{ Role, Content string }
		}
		if r.Header.Get("Authorization") != "Bearer "+porta.FakeKey || r.URL.Path != "/v1/chat/completions" || json.Unmarshal(body, &q) != nil ||
			q.Model != "model-de-prova" || q.MaxTokens != 4096 || MaxTokens != 4096 || len(q.Messages) != 2 || q.Messages[0].Role != "system" || q.Messages[0].Content != model.System ||
			q.Messages[1].Role != "user" || !strings.Contains(q.Messages[1].Content, `"detector":"pr_aturada/1"`) {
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
		"ok":       {`{"model":"model-de-prova-2612","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"La PR fa dies que no es mou."}}]}`, nil},
		"chunks":   {`{"model":"model-de-prova-2612","choices":[{"finish_reason":"stop","message":{"content":[{"type":"thinking","thinking":[]},{"type":"text","text":"La PR fa dies que no es mou."}]}}]}`, nil},
		"cut":      {`{"model":"m","choices":[{"finish_reason":"length","message":{"content":"La PR"}}]}`, model.ErrText},
		"link":     {`{"model":"m","choices":[{"finish_reason":"stop","message":{"content":"mira https://exemple.invalid"}}]}`, model.ErrText},
		"none":     {`{"model":"m","choices":[]}`, model.ErrProvider},
		"two":      {`{"model":"m","choices":[{"finish_reason":"stop","message":{"content":"a"}},{"finish_reason":"stop","message":{"content":"b"}}]}`, model.ErrProvider},
		"number":   {`{"model":"m","choices":[{"finish_reason":"stop","message":{"content":7}}]}`, model.ErrProvider},
		"not json": {`hola`, model.ErrProvider},
	} {
		answer = tc.body
		a, err := c.Explica(context.Background(), ev)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
		if tc.want == nil && (a.Text != "La PR fa dies que no es mou." || a.Model != "model-de-prova-2612") {
			t.Errorf("%s: %+v", name, a)
		}
	}
}
