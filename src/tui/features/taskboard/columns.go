package taskboard

var taskLanes = [LaneCount]string{
	Todo:             "未着手",
	Design:           "設計中",
	DesignComplete:   "設計完了",
	Work:             "進行中",
	Review:           "レビュー中",
	Done:             "完了",
	FailedOrCanceled: "失敗・中止",
}

type Mode int

const (
	Manual Mode = iota
	RunHistory
)

func (mode Mode) columns() []int {
	if mode == RunHistory {
		return []int{Work, Done, FailedOrCanceled}
	}
	return []int{Todo, Design, DesignComplete, Work, Review, Done, FailedOrCanceled}
}
