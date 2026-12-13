package board

import "testing"

func runAttempt(t *testing.T, c *Card, outcome, result string) {
	t.Helper()
	previous := c.Attempt
	attempt := c.QueueAttempt()
	if attempt != previous+1 || c.Status != Starting || c.Result != "" {
		t.Fatalf("起動予約: %+v", c)
	}
	if !c.MarkAttemptRunning(attempt, "pane") || !c.IsRunningAttempt(attempt) {
		t.Fatalf("実行開始: %+v", c)
	}
	c.FinishAttempt(attempt, c.Phase, outcome, result)
}

func requestRevision(t *testing.T, c *Card, phase string) {
	t.Helper()
	runAttempt(t, c, Done, "初版")
	if err := c.PreparePhase(phase, "  修正点  "); err != nil {
		t.Fatal(err)
	}
	if phase == DesignPhase && (c.Design != "初版" || c.Feedback != "修正点") {
		t.Fatalf("設計差し戻し: %+v", *c)
	}
	if phase == ImplementationPhase && (c.PreviousResult != "初版" || c.ImplementationFeedback != "修正点") {
		t.Fatalf("実装差し戻し: %+v", *c)
	}
}

func TestManualReviewTransitions(t *testing.T) {
	for _, tc := range []struct {
		name         string
		revise, fail bool
	}{
		{name: "初回で承認"},
		{name: "両フェーズで差し戻し", revise: true},
		{name: "両フェーズで失敗後に再試行", fail: true},
		{name: "差し戻し後に失敗して再試行", revise: true, fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Card{Status: Todo}
			for _, phase := range []string{DesignPhase, ImplementationPhase} {
				if err := c.PreparePhase(phase, ""); err != nil {
					t.Fatal(err)
				}
				if c.Phase != phase {
					t.Fatalf("フェーズ = %q, 期待値 = %q", c.Phase, phase)
				}
				if tc.revise {
					requestRevision(t, &c, phase)
				}
				if tc.fail {
					runAttempt(t, &c, Failed, "中断")
					if c.Status != Failed || c.Result != "中断" || c.Phase != phase || c.CanReviewDesign() || c.CanReviewResult() {
						t.Fatalf("失敗後: %+v", c)
					}
				}
				// 再試行もワーカーと同じく、保存済みのフェーズで予約する。
				runAttempt(t, &c, Done, phase+"完了")
				if phase == DesignPhase && (!c.CanReviewDesign() || c.Design != "design完了" || c.Result != "") {
					t.Fatalf("設計承認待ち: %+v", c)
				}
			}
			if !c.CanReviewResult() || c.Result != "implementation完了" || c.Design != "design完了" {
				t.Fatalf("実装レビュー待ち: %+v", c)
			}
			if !c.ApproveResult() || c.Status != Done {
				t.Fatalf("承認後: %+v", c)
			}
			want := c
			want.Status, want.ReopenCount = AwaitingResultReview, 1
			if !c.Reopen() || !c.Equal(want) || !c.ApproveResult() {
				t.Fatalf("レビュー再開と再承認: %+v", c)
			}
		})
	}
}

func TestDirectAndScheduledAttempts(t *testing.T) {
	for _, tc := range []struct {
		name string
		card Card
	}{
		{"直接実行", Card{Status: Todo}},
		{"定期実行", Card{Status: Todo, ScheduleID: 7, Source: "定期 #7"}},
		{"旧形式の定期実行", Card{Status: Todo, Source: "定期 #7"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.card
			runAttempt(t, &c, Done, "完了")
			if c.Status != Done || c.Result != "完了" || c.CanReviewDesign() || c.CanReviewResult() || c.Reopen() {
				t.Fatalf("直接実行後: %+v", c)
			}
		})
	}
}

func TestCancelReopenAndLateResult(t *testing.T) {
	c := Card{Status: Running, Phase: ImplementationPhase, Attempt: 2, Pane: "old",
		Design: "設計案", Feedback: "再設計", PreviousResult: "初版", ImplementationFeedback: "修正"}
	lateResult := func() {
		t.Helper()
		before := c
		c.FinishAttempt(2, ImplementationPhase, Done, "古い結果")
		if !c.Equal(before) {
			t.Fatalf("遅れて届いた結果を反映しました: %+v", c)
		}
	}
	if !c.Cancel() || c.Status != Canceled {
		t.Fatal(c)
	}
	lateResult()
	want := c
	want.Status, want.Phase, want.Pane, want.ReopenCount = Todo, "", "", 1
	if !c.Reopen() || !c.Equal(want) {
		t.Fatalf("再オープン後: %+v", c)
	}
	lateResult()
	if c.QueueAttempt() != 3 || !c.MarkAttemptRunning(3, "new") || c.Design != "" || c.Feedback != "" || c.PreviousResult != "" || c.ImplementationFeedback != "" {
		t.Fatalf("再開時に前回の作業が残っています: %+v", c)
	}
	lateResult()
}

func TestRejectedTransitionsPreserveCard(t *testing.T) {
	for _, tc := range []struct {
		name   string
		card   Card
		action func(*Card) bool
	}{
		{"設計前に実装", Card{Status: Todo}, func(c *Card) bool { return c.PreparePhase(ImplementationPhase, "") == nil }},
		{"定期カードで設計", Card{Status: Todo, ScheduleID: 7}, func(c *Card) bool { return c.PreparePhase(DesignPhase, "") == nil }},
		{"設計段階で結果承認", Card{Status: AwaitingDesignReview, Phase: DesignPhase}, (*Card).ApproveResult},
		{"実行中に再オープン", Card{Status: Running}, (*Card).Reopen},
		{"完了後にキャンセル", Card{Status: Done, Phase: ImplementationPhase}, (*Card).Cancel},
		{"定期カードを未着手に戻す", Card{Status: Canceled, Source: "定期 #7"}, (*Card).Reopen},
		{"定期カードをレビューに戻す", Card{Status: Done, Phase: ImplementationPhase, ScheduleID: 7}, (*Card).Reopen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.card
			c.Attempt, c.Design, c.Result = 4, "保存した設計", "保存した結果"
			before := c
			if tc.action(&c) || !c.Equal(before) {
				t.Fatalf("禁止された操作後: %+v", c)
			}
		})
	}
}
