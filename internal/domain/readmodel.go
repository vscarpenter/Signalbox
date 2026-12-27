package domain

// These are types that a client reads. Every member is always in the JSON. A
// nil pointer is null, which says that the value is unknown or does not apply,
// and a list without elements is an empty array.
//
// Repo, TaskCard and Snapshot do not have all members of the wire spec yet.

// ServerMeta describes the daemon.
type ServerMeta struct {
	Version         string     `json:"version"` // a semantic version, or "dev"
	BuildID         string     `json:"buildId"` // a new value means that the daemon was replaced
	Mode            ServerMode `json:"mode"`
	ContractVersion int64      `json:"contractVersion"`
	ServerTime      Timestamp  `json:"serverTime"`      // when the daemon built the answer
	SessionRequired bool       `json:"sessionRequired"` // whether operator routes need the operator session
	PriceTableDate  *Date      `json:"priceTableDate"`  // nil until a price table is loaded
}

// Repo is a registered repository. Its id says nothing about its path or its
// GitHub name.
type Repo struct {
	ID          RepoID `json:"id"`
	DisplayName string `json:"displayName"`
}

// TaskCard is the state of one task: one card for each registered repository,
// worktree and branch.
//
// A card keeps its branch while its worktree is detached, for example in a
// stopped rebase. Only a card that is keyed by the path of its worktree has none.
type TaskCard struct {
	ID              TaskID         `json:"id"`
	RepoID          RepoID         `json:"repoId"`
	Branch          *string        `json:"branch"` // nil for a card that is keyed by its path
	Agent           *AgentIdentity `json:"agent"`  // nil when no session ever attached
	Title           string         `json:"title"`
	Stage           TaskStage      `json:"stage"`
	LastHeartbeatAt *Timestamp     `json:"lastHeartbeatAt"` // server time; nil without a session
	Cost            Cost           `json:"cost"`
}

// AgentIdentity says who works on a task. Each member can be unknown.
type AgentIdentity struct {
	AgentID           *string `json:"agentId"` // declared by the runner, as the role is
	AgentRole         *string `json:"agentRole"`
	GitAuthorName     *string `json:"gitAuthorName"` // from the git settings of the worktree, as the address is
	GitAuthorEmail    *string `json:"gitAuthorEmail"`
	GitHubActor       *string `json:"githubActor"`       // the author of the pull request
	IsPersonalAccount *bool   `json:"isPersonalAccount"` // whether the author, or who merged, is a login of the operator
	TokenScopeSummary *string `json:"tokenScopeSummary"`
}

// Cost is what a task has cost, added up over its sessions.
type Cost struct {
	Source       CostSource   `json:"source"`
	CostMicroUSD *MicroUSD    `json:"costMicroUsd"` // nil when the sum, or a part of it, is unknown
	Tokens       *TokenCounts `json:"tokens"`       // nil when the sum, or a part of it, is unknown
	Reason       *string      `json:"reason"`       // why CostMicroUSD is nil
	UpdatedAt    *Timestamp   `json:"updatedAt"`    // nil before the first report
}

// Snapshot is the whole state that a client starts from.
type Snapshot struct {
	Server ServerMeta `json:"server"`
	Repos  []Repo     `json:"repos"`
	Tasks  []TaskCard `json:"tasks"`
}
