package domain

// An enum is a string on the wire, one of a fixed list. Its constants have the
// name of the type and the value, in the order of the wire spec, and the
// registry lists them again.
//
// An enum has no decoder that refuses other values: a client keeps a value
// that it does not know, and only a request must not have one.

// TaskStage is where a task stands on the board.
type TaskStage string

const (
	TaskStageQueued   TaskStage = "queued"
	TaskStageWorking  TaskStage = "working"
	TaskStageNeedsYou TaskStage = "needs_you"
	TaskStageInReview TaskStage = "in_review"
	TaskStageDone     TaskStage = "done"
	TaskStageFailed   TaskStage = "failed"
	TaskStageCanceled TaskStage = "canceled"
)

// ServerMode says whether the daemon does real work or runs with --simulate.
type ServerMode string

const (
	ServerModeLive     ServerMode = "live"
	ServerModeSimulate ServerMode = "simulate"
)

// CostSource says where the figures of a Cost come from.
type CostSource string

const (
	CostSourceNone               CostSource = "none" // no spend was reported yet
	CostSourceRunnerReported     CostSource = "runner_reported"
	CostSourceTranscriptEstimate CostSource = "transcript_estimate"
	CostSourceSimulator          CostSource = "simulator"
)
