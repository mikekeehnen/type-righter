package prompt

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

const EnvPromptFile = "TYPE_RIGHTER_PROMPT_FILE"
const DefaultText = "The quick brown fox jumps over the lazy dog"

var DefaultPrompts = []string{
	"The quick brown fox jumps over the lazy dog while bright stars shimmer in the winter sky.",
	"Typing with steady rhythm builds speed, confidence, and control over every keystroke you make.",
	"Small improvements repeated daily can transform awkward practice into smooth and accurate performance.",
	"Clean code is easier to read, easier to test, and much easier to maintain under pressure.",
	"Focus on consistency first, then push pace when your hands can move without tense mistakes.",
	"A calm posture and relaxed shoulders often improve both typing speed and long session comfort.",
	"Precision matters because one wrong character can change meaning, break commands, or fail tests.",
	"Great developers practice fundamentals until routine actions feel effortless even during complex tasks.",
	"Short focused sessions usually beat long distracted sessions when learning a technical skill quickly.",
	"Strong habits compound quietly until your output looks polished, fast, and professionally reliable.",
	"Read the whole sentence ahead and let your fingers follow a clear plan across the keyboard.",
	"Accuracy creates speed over time because fewer corrections means more forward momentum on each line.",
	"Discipline in practice feels slow at first, but it pays off when deadlines demand flawless execution.",
	"Break difficult passages into chunks, master each chunk, then connect them into one fluent flow.",
	"Reliable performance comes from repetition, reflection, and gradual challenges that stretch your current limits.",
	"Your best typing form balances speed, control, and endurance without sacrificing clarity or correctness.",
	"Take brief pauses to reset your breathing, then return with sharper focus and cleaner technique.",
	"Progress is easier to notice when you track words per minute and accuracy after every practice run.",
	"The fastest path to mastery is deliberate practice with feedback, patience, and consistent effort.",
	"Every session is a chance to improve timing, reduce hesitation, and build trust in your hands.",
}

func RandomDefaultPrompt() string {
	clean := make([]string, 0, len(DefaultPrompts))
	for _, p := range DefaultPrompts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			clean = append(clean, trimmed)
		}
	}

	if len(clean) == 0 {
		return DefaultText
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return clean[rng.Intn(len(clean))]
}

type Source interface {
	Load(ctx context.Context) (string, error)
}

type StaticSource struct {
	Text string
}

func (s StaticSource) Load(_ context.Context) (string, error) {
	text := strings.TrimSpace(s.Text)
	if text == "" {
		return "", errors.New("static prompt is empty")
	}
	return text, nil
}

type FileSource struct {
	Path string
}

func (s FileSource) Load(_ context.Context) (string, error) {
	if strings.TrimSpace(s.Path) == "" {
		return "", errors.New("prompt file path is empty")
	}

	b, err := os.ReadFile(s.Path)
	if err != nil {
		return "", fmt.Errorf("read prompt file: %w", err)
	}

	text := strings.TrimSpace(string(b))
	if text == "" {
		return "", errors.New("prompt file is empty")
	}

	return text, nil
}

type ListSource struct {
	Prompts []string
}

func (s ListSource) Load(_ context.Context) (string, error) {
	if len(s.Prompts) == 0 {
		return "", errors.New("prompt list is empty")
	}

	clean := make([]string, 0, len(s.Prompts))
	for _, p := range s.Prompts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	if len(clean) == 0 {
		return "", errors.New("prompt list has no valid prompts")
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return clean[rng.Intn(len(clean))], nil
}

type ChainSource struct {
	Sources []Source
}

func (s ChainSource) Load(ctx context.Context) (string, error) {
	var errs []string
	for _, source := range s.Sources {
		if source == nil {
			continue
		}
		text, err := source.Load(ctx)
		if err == nil {
			return text, nil
		}
		errs = append(errs, err.Error())
	}

	if len(errs) == 0 {
		return "", errors.New("no prompt sources configured")
	}

	return "", fmt.Errorf("all prompt sources failed: %s", strings.Join(errs, "; "))
}

type Config struct {
	PromptText string
	PromptFile string
}

func ResolveSource(cfg Config) Source {
	if text := strings.TrimSpace(cfg.PromptText); text != "" {
		return StaticSource{Text: text}
	}

	if file := strings.TrimSpace(cfg.PromptFile); file != "" {
		return FileSource{Path: file}
	}

	if file := strings.TrimSpace(os.Getenv(EnvPromptFile)); file != "" {
		return FileSource{Path: file}
	}

	return ChainSource{Sources: []Source{
		ListSource{Prompts: DefaultPrompts},
		StaticSource{Text: DefaultText},
	}}
}
