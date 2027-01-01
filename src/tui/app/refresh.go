package app

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"slices"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/scheduler"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/herdr"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/agentlist"
)

type boardSnapshot struct {
	readAt                time.Time
	state                 board.State
	active                bool
	schedulerErr, readErr error
}

func readBoard(s store.Store) boardSnapshot {
	b := boardSnapshot{readAt: time.Now()}
	b.state, b.readErr = s.Read()
	if b.readErr == nil {
		b.active, b.schedulerErr = scheduler.Running(s)
	}
	return b
}

type sessionSnapshot struct {
	panes  []herdr.Pane
	spaces []herdr.Workspace
	err    error
}

func readSession(ctx context.Context, bin string) sessionSnapshot {
	panes, err := herdr.ListPanesContext(ctx, bin)
	if err != nil {
		return sessionSnapshot{err: fmt.Errorf("ペイン一覧: %w", err)}
	}
	spaces, err := herdr.ListWorkspacesContext(ctx, bin)
	if err != nil {
		return sessionSnapshot{panes: panes, err: fmt.Errorf("ワークスペース一覧: %w", err)}
	}
	return sessionSnapshot{panes: panes, spaces: spaces}
}

func (u *boardUI) poll(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	sidebar := workspaceSidebar{id: os.Getenv("HERDR_WORKSPACE_ID")}
	if sidebar.id != "" {
		if err := herdr.RenameWorkspace(ctx, u.herdr, sidebar.id, "🏭 factoryboard"); err != nil && ctx.Err() == nil {
			u.app.QueueUpdateDraw(func() { u.notice.SetText("ワークスペース名を変更できませんでした: " + err.Error()) })
		}
	}
	for {
		session := readSession(ctx, u.herdr)
		if ctx.Err() != nil {
			return
		}
		b := readBoard(u.store)
		if ctx.Err() != nil {
			return
		}
		u.app.QueueUpdate(func() {
			if u.applyRefresh(b, session) {
				u.app.ForceDraw()
			}
		})
		sidebar.update(ctx, u.herdr, b)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (u *boardUI) applyRefresh(b boardSnapshot, session sessionSnapshot) bool {
	notice := u.notice.GetText(false)
	sessionChanged := false
	if session.panes != nil && !slices.Equal(session.panes, u.panes) {
		u.panes = session.panes
		sessionChanged = true
	}
	if session.spaces != nil && !slices.Equal(session.spaces, u.spaces) {
		u.spaces = session.spaces
		sessionChanged = true
	}
	draw := u.renderBoard(b, sessionChanged)
	if u.activePage() == "reviews" && u.reviews.SyncIfDue(time.Now()) {
		draw = true
	}
	if u.voice != nil {
		u.updateVoiceInput()
		draw = true
	}

	// バックグラウンドの通知で、直前の操作結果を上書きしない。
	message := ""
	if session.err != nil {
		message = session.err.Error()
	}
	if current := u.notice.GetText(false); current != message && (current == "" || current == u.sessionError) {
		u.notice.SetText(message)
	}
	u.sessionError = message
	return draw || notice != u.notice.GetText(false)
}

// 操作直後は保存済みボードを読み直し、Herdr の一覧には直近の取得結果を使う。
func (u *boardUI) refresh() bool {
	snapshot := readBoard(u.store)
	u.renderBoard(snapshot, false)
	u.showWorkDir()
	return snapshot.readErr == nil
}

func (u *boardUI) renderBoard(snapshot boardSnapshot, sessionChanged bool) bool {
	previous := u.board
	// 取得中にユーザーが編集した場合は、操作後に読み直した状態を優先する。
	if snapshot.readAt.Before(previous.readAt) {
		snapshot = previous
	} else if snapshot.readErr != nil {
		u.notice.SetText(snapshot.readErr.Error())
		snapshot = previous
	}
	u.board = snapshot
	b := snapshot.state
	first := previous.readAt.IsZero()
	dirChanged := u.renderedDir != u.workDir
	u.renderedDir = u.workDir
	cardsChanged := first || !reflect.DeepEqual(previous.state.Cards, b.Cards)
	rulesChanged := first || !reflect.DeepEqual(previous.state.Schedules, b.Schedules)
	projectsChanged := first || previous.state.Dir != b.Dir || !slices.Equal(previous.state.Projects, b.Projects)
	if cardsChanged || rulesChanged || projectsChanged {
		dirs := b.ProjectDirs()
		projectsChanged = first || !slices.Equal(dirs, u.projects)
		u.projects = dirs
	}
	cardListsChanged := cardsChanged || projectsChanged || dirChanged
	if cardListsChanged {
		u.tasksDirty, u.historyDirty = true, true
		u.renderCurrentCards()
	}
	// 保存内容が同じでも次回の実行日時は分単位で変わる。
	minuteChanged := len(b.Schedules) > 0 && !snapshot.readAt.Truncate(time.Minute).Equal(previous.readAt.Truncate(time.Minute))
	schedulerChanged := previous.active != snapshot.active || (previous.schedulerErr == nil) != (snapshot.schedulerErr == nil)
	schedulesChanged := rulesChanged || dirChanged || minuteChanged || schedulerChanged
	if schedulesChanged {
		u.schedules.Render(b.Schedules, u.workDir, snapshot.active, snapshot.schedulerErr)
	}
	if snapshot.schedulerErr != nil {
		u.notice.SetText(snapshot.schedulerErr.Error())
	}
	if sessionChanged || first || (cardsChanged && len(u.panes) > 0) {
		u.agents.Render(agentlist.Build(u.panes, u.spaces, b.Cards))
		u.updateHeader()
	}
	if cardListsChanged || schedulesChanged {
		u.refreshPage(b)
		u.showWorkDir()
		return true
	}
	if u.activePage() == "detail" {
		u.detail.Refresh(b)
		return true
	}
	return sessionChanged || (u.activePage() == "tasks" && u.tasks.ShowingElapsed())
}

// 非表示のボードは次に表示するときに、最新のカードから一度だけ組み立てる。
func (u *boardUI) renderCurrentCards() {
	switch {
	case u.tab == taskTab && u.tasksDirty:
		u.tasks.Render(u.board.state.Cards, u.projects, u.workDir)
		u.tasksDirty = false
	case u.tab == automationTab && u.showHistory && u.historyDirty:
		u.history.Render(u.board.state.Cards, u.projects, u.workDir)
		u.historyDirty = false
	}
}

func (u *boardUI) refreshPage(b board.State) {
	switch u.activePage() {
	case "task-search":
		u.renderTaskSearch()
	case "pending-reviews":
		if u.renderPendingReviews() == 0 {
			u.closeEmptyPendingReviews()
		}
	case "detail":
		u.detail.Refresh(b)
	case "chat":
		u.refreshChat(b)
	}
}
