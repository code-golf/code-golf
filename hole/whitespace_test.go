package hole

import (
	"strings"
	"testing"

	"github.com/code-golf/code-golf/config"
)

func TestWhitespaceAnswers(t *testing.T) {
	h := config.ExpHoleByID["whitespace"]
	if h == nil || h.Experiment != 2814 || h.AnswerFunc == nil {
		t.Fatal("Whitespace must be registered as experimental with an answer function")
	}

	answers := h.AnswerFunc()
	if len(answers) != 2 {
		t.Fatalf("got %d runs, want 2", len(answers))
	}
	for _, answer := range answers {
		if len(answer.Args) != 14 {
			t.Fatalf("got %d arguments, want 14", len(answer.Args))
		}
		for _, arg := range answer.Args {
			if arg == "" || strings.Trim(arg, " \t\n") != "" {
				t.Fatal("arguments must contain literal Whitespace source")
			}
		}

		// All 14 results have a separator, and the whitespace output case
		// contains two extra line feeds. One separator belongs to an empty result.
		if strings.Count(answer.Answer, "\n") != 16 || strings.Count(answer.Answer, "\n\n") != 2 {
			t.Fatal("missing blank result or embedded whitespace")
		}
		if defaultJudge(Run{Answer: answer.Answer}) != strings.TrimSuffix(answer.Answer, "\n") {
			t.Fatal("the default judge must preserve significant output whitespace")
		}
		for ch := ' '; ch <= '~'; ch++ {
			if !strings.ContainsRune(answer.Answer, ch) {
				t.Errorf("missing printable ASCII character %q", ch)
			}
		}
		if !strings.ContainsRune(answer.Answer, '\t') {
			t.Error("missing literal tab in output")
		}
	}
}
