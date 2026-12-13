package worker

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestPhasePromptIncludesOnlyReviewedChat(t *testing.T) {
	for _, phase := range []string{"", board.DesignPhase, board.ImplementationPhase} {
		c := board.Card{Phase: phase, Prompt: "依頼本文", Design: "設計案", AttemptChatTurns: 1,
			Chat: []board.ChatTurn{{Question: "最初の質問", Reply: "合意した内容"}, {Question: "実行開始後の質問", Reply: "後からの回答"}}}
		prompt := taskRequest(c).Prompt
		if !strings.Contains(prompt, "合意した内容") || strings.Contains(prompt, "後からの回答") {
			t.Fatalf("%s の作業に渡した会話が異なります: %s", phase, prompt)
		}
	}
}

func TestRequestPolicies(t *testing.T) {
	c := board.Card{Agent: board.Claude, Prompt: "依頼", Phase: board.DesignPhase, Design: "承認済みの案", Chat: []board.ChatTurn{{Question: "相談", Agent: board.Codex}}}
	design := taskRequest(c)
	if !design.ReadOnly || design.EmptyResultError == "" || !strings.Contains(design.Prompt, "設計案を作成") {
		t.Fatal(design)
	}
	c.Phase = board.ImplementationPhase
	if req := taskRequest(c); req.ReadOnly || req.Agent != board.Claude || !strings.Contains(req.Prompt, c.Design) {
		t.Fatal(req)
	}
	if req := chatRequest(c, "/project"); !req.ReadOnly || req.Agent != board.Codex || req.EmptyResultError != "回答を取得できませんでした" || req.Dir != "/project" {
		t.Fatal(req)
	}
}
