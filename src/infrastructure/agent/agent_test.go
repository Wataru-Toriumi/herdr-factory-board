package agent

import (
	"context"
	"errors"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestCanceledAgentOutcomeKeepsPartialMessage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := Request{ReadOnly: true}
	status, result := req.outcome(ctx, "途中までの設計案\n", errors.New("signal: killed"))
	if status != board.Canceled || result != "途中までの設計案" {
		t.Fatalf("中止後の結果: %q, %q", status, result)
	}
}

func TestEmptyChatReply(t *testing.T) {
	req := Request{EmptyResultError: "回答を取得できませんでした"}
	status, result := req.outcome(context.Background(), " \n", nil)
	if status != board.Failed || result != "回答を取得できませんでした" {
		t.Fatalf("空の回答: %s, %q", status, result)
	}
}
