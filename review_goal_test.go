package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/loop"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
)

type reviewRequests struct {
	t       *testing.T
	replies []string
}

func (r *reviewRequests) Request(_ context.Context, req loop.Request) (*provider.Response, []any, error) {
	if len(r.replies) == 0 {
		r.t.Fatal("extra review request")
	}
	if len(r.replies) == 1 {
		feedback := req.Input[len(req.Input)-1].(map[string]any)["content"].(string)
		if !strings.Contains(feedback, "model response missing violations") {
			r.t.Fatalf("feedback: %s", feedback)
		}
	}
	args := r.replies[0]
	r.replies = r.replies[1:]
	return &provider.Response{Items: []map[string]any{{"type": "function_call", "call_id": "review", "name": "submit_review", "arguments": args}}}, req.Input, nil
}

func TestReviewGoal(t *testing.T) {
	for _, second := range []string{"{}", `{"violations":["finding"]}`} {
		r := &reviewRequests{t, []string{"{}", second}}
		got, err := runReview(context.Background(), provider.Role{}, "review", "source", r)
		if len(r.replies) != 0 {
			t.Fatal("missing retry")
		}
		if second == "{}" {
			if err == nil || err.Error() != "model response missing violations" {
				t.Fatalf("unchanged review: %v", err)
			}
		} else if err != nil || len(got) != 1 || got[0] != "finding" {
			t.Fatalf("corrected review: %v, %v", got, err)
		}
	}
}

type interruptedReview struct{ s *sys.Session }

func (r interruptedReview) Request(ctx context.Context, _ loop.Request) (*provider.Response, []any, error) {
	r.s.Interrupt("SIGINT")
	return nil, nil, ctx.Err()
}

func TestReviewGoalInterrupt(t *testing.T) {
	s := sys.New()
	_, err := runReview(s.Context(), provider.Role{}, "review", "source", interruptedReview{s})
	var in *sys.Interrupted
	if !errors.As(err, &in) || in.ExitCode() != 130 {
		t.Fatalf("got %v (%T), want SIGINT exit 130", err, err)
	}
}
