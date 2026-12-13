package worker

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/worktree"
)

func TestWorktreesPerTask(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "my app")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	git("init", "-b", "main")
	write := func(dir, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "file"), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(project, "元")
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "init")
	write(project, "未保存")
	base, err := worktree.Head(project)
	if err != nil {
		t.Fatal(err)
	}
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NewCard("設計", project, "")
		b.NewCard("並行作業", project, "")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	read := func(index int) board.Card {
		b, err := s.Read()
		if err != nil {
			t.Fatal(err)
		}
		return b.Cards[index]
	}
	if err := CreateWorktree(s, read(0), "main", base); err == nil || read(0).Worktree != nil {
		t.Fatal("既存ブランチを使用しました")
	}
	if err := CreateWorktree(s, read(0), "one", "old"); err == nil {
		t.Fatal("作成元を再確認できません")
	}
	if err := CreateWorktree(s, read(0), "one", base); err != nil {
		t.Fatal(err)
	}
	first := read(0)
	if err := worktree.Verify(first); err != nil {
		t.Fatal(err)
	}
	write(first.ExecutionDir(), "作業中")
	if err := CreateWorktree(s, read(1), "one", base); err == nil {
		t.Fatal("別の作業先を再使用しました")
	}
	if err := CreateWorktree(s, read(1), "two", base); err != nil {
		t.Fatal(err)
	}
	second := read(1)
	if first.Dir != project || second.Dir != project || first.ExecutionDir() == second.ExecutionDir() || first.Worktree.Base != base || second.Worktree.Branch != "two" {
		t.Fatalf("専用作業先: %+v %+v", first.Worktree, second.Worktree)
	}
	if err := s.ChangeCardProject(first, s.Dir); err == nil {
		t.Fatal("作業先が上書きされました")
	}
	for _, phase := range []string{"", board.DesignPhase, board.ImplementationPhase} {
		c := first
		c.Phase = phase
		if taskRequest(c).Dir != first.Worktree.Dir {
			t.Fatal("別の作業先に切り替わりました")
		}
	}
	if err := s.EditCard(first.ID, func(c *board.Card) error {
		c.Status = board.Failed
		c.Phase = board.ImplementationPhase
		c.Design = "設計"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := Retry(s, "true", read(0)); err != nil {
		t.Fatal(err)
	}
	if read(0).ExecutionDir() != first.ExecutionDir() {
		t.Fatal("再試行で作業先が変わりました")
	}
	for dir, want := range map[string]string{project: "未保存", first.ExecutionDir(): "作業中", second.ExecutionDir(): "元"} {
		data, err := os.ReadFile(filepath.Join(dir, "file"))
		if err != nil || string(data) != want {
			t.Fatalf("%s: %s %v", dir, data, err)
		}
	}
	git("-C", second.ExecutionDir(), "switch", "-c", "unrelated")
	if err := worktree.Verify(second); err == nil || !strings.Contains(err.Error(), "two") {
		t.Fatal("ブランチの変更を検出できません")
	}
}

func TestManageWorktree(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	project := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = project
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	git("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(project, ".gitignore"), []byte("local\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "init")
	base, err := worktree.Head(project)
	if err != nil {
		t.Fatal(err)
	}
	var seen board.Card
	if err := s.Edit(func(b *board.State) error { seen = *b.NewCard("確認", project, ""); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := CreateWorktree(s, seen, "topic", base); err != nil {
		t.Fatal(err)
	}
	if err := s.EditCard(seen.ID, func(c *board.Card) error {
		c.Status = board.Done
		seen = *c
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	root := seen.Worktree.Root
	for _, name := range []string{"worker-1.lock", "chat-1.lock"} {
		l, err := s.Lock(name, true)
		if err != nil {
			t.Fatal(err)
		}
		err = ManageWorktree(s, seen, false)
		l.Close()
		if err == nil {
			t.Fatalf("%s 保持中に削除できました", name)
		}
	}
	for _, name := range []string{"local", "untracked", ".gitignore"} {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("変更"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := ManageWorktree(s, seen, false); err == nil {
			t.Fatalf("%s が残ったまま削除できました", name)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	git("-C", root, "restore", ".gitignore")
	git("-C", root, "switch", "-c", "other")
	if err := ManageWorktree(s, seen, false); err == nil {
		t.Fatal("別ブランチを削除できました")
	}
	git("-C", root, "switch", "topic")
	if err := ManageWorktree(s, seen, false); err != nil {
		t.Fatal(err)
	}
	if st, err := worktree.Inspect(seen); err != nil || !st.Missing {
		t.Fatalf("削除後 = %+v, %v", st, err)
	}
	git("show-ref", "--verify", "refs/heads/topic")
	if err := ManageWorktree(s, seen, true); err != nil {
		t.Fatal(err)
	}
	if err := worktree.Verify(seen); err != nil {
		t.Fatal(err)
	}
	if err := ManageWorktree(s, seen, true); err == nil {
		t.Fatal("既存の作業先を上書きしました")
	}
	if err := s.EditCard(seen.ID, func(c *board.Card) error { c.Status = board.Running; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := ManageWorktree(s, seen, false); err == nil {
		t.Fatal("古いカードで削除できました")
	}
	seen.Status = board.Running
	if err := ManageWorktree(s, seen, false); err == nil {
		t.Fatal("実行中に削除できました")
	}
}
