package domain

import "strings"

// The samples show the forms of the wire types, and the golden files are their
// JSON. Together they show every nullable member as null and with a value, and
// every enum value except those that registry_test.go lists with a reason. Their
// texts are examples: they fix no wording, and no daemon sends these values.

const (
	attachedTaskID  TaskID = "task_01a2b302-75f4-7000-ad26-1b95a68b93d3"
	unmanagedTaskID TaskID = "task_01a2b32f-2d92-7000-8000-000000000002"
	sampleRepoID    RepoID = "repo_01a292bb-a220-7000-8a3e-a809f9f261dc"
)

// The times of the samples, on 2026-12-26 in UTC.
var (
	sampleSpendTime     = TimestampFromUnixMilli(1798302521900) // 16:28:41.900
	sampleHeartbeatTime = TimestampFromUnixMilli(1798302537014) // 16:28:57.014
	sampleServerTime    = TimestampFromUnixMilli(1798302543250) // 16:29:03.250
)

func serverMetaSamples() map[string]ServerMeta {
	return map[string]ServerMeta{
		"live": {
			Version:         "0.1.0",
			BuildID:         "v0.1.0",
			Mode:            ServerModeLive,
			ContractVersion: 1,
			ServerTime:      sampleServerTime,
			SessionRequired: true,
			PriceTableDate:  new(Date("2026-12-01")),
		},
		"simulate": {
			Version:         "dev",
			BuildID:         "dev",
			Mode:            ServerModeSimulate,
			ContractVersion: 1,
			ServerTime:      sampleServerTime,
		},
	}
}

func repoSamples() map[string]Repo {
	return map[string]Repo{
		"registered": {ID: sampleRepoID, DisplayName: "checkout-service"},
	}
}

func taskCardSamples() map[string]TaskCard {
	attached := TaskCard{
		ID:              attachedTaskID,
		RepoID:          sampleRepoID,
		Branch:          new("fix/flaky-payment-tests"),
		Agent:           new(agentIdentitySamples()["known"]),
		Title:           "Fix the flaky payment tests",
		Stage:           TaskStageWorking,
		LastHeartbeatAt: new(sampleHeartbeatTime),
		Cost:            costSamples()["runner_reported"],
	}
	samples := map[string]TaskCard{
		"agent_attached": attached,
		"unmanaged": {
			ID:     unmanagedTaskID,
			RepoID: sampleRepoID,
			Title:  "checkout-service-detached",
			Stage:  TaskStageWorking, // every new card starts here
			Cost:   costSamples()["none"],
		},
	}
	otherStages := []TaskStage{TaskStageQueued, TaskStageNeedsYou, TaskStageInReview, TaskStageDone, TaskStageFailed, TaskStageCanceled}
	for _, stage := range otherStages {
		card := attached
		card.Stage = stage
		samples[string(stage)] = card
	}
	return samples
}

func agentIdentitySamples() map[string]AgentIdentity {
	return map[string]AgentIdentity{
		"known": {
			AgentID:           new("payments-agent"),
			AgentRole:         new("test-fixer"),
			GitAuthorName:     new("Dev Example"),
			GitAuthorEmail:    new("dev@example.com"),
			GitHubActor:       new("acme-agent"),
			IsPersonalAccount: new(false),
			TokenScopeSummary: new("contents: read"),
		},
		"unknown": {},
	}
}

func costSamples() map[string]Cost {
	tokens := tokenCountsSamples()["each_class"]
	return map[string]Cost{
		"none": {Source: CostSourceNone, Reason: new("No spend was reported")},
		"runner_reported": {
			Source:       CostSourceRunnerReported,
			CostMicroUSD: new(MicroUSD(1420000)),
			Tokens:       new(tokens),
			UpdatedAt:    new(sampleSpendTime),
		},
		"transcript_estimate": {
			Source:    CostSourceTranscriptEstimate,
			Tokens:    new(tokens),
			Reason:    new("A model of this task has no price"),
			UpdatedAt: new(sampleSpendTime),
		},
		"simulator": {
			Source:       CostSourceSimulator,
			CostMicroUSD: new(MicroUSD(1420000)),
			UpdatedAt:    new(sampleSpendTime),
		},
	}
}

func tokenCountsSamples() map[string]TokenCounts {
	return map[string]TokenCounts{
		"each_class": {Input: 48210, Output: 9120, CacheRead: 512400, CacheWrite: 30800},
	}
}

func keepAliveSamples() map[string]KeepAlive {
	return map[string]KeepAlive{"sent": {ServerTime: sampleServerTime}}
}

const sampleErrorMessage = "One sentence that tells a person what went wrong."

// errorEnvelopeSamples has one sample for each code without members of its own.
func errorEnvelopeSamples() map[string]ErrorEnvelope {
	codes := []ErrorCode{
		ErrorCodeInvalidJSON, ErrorCodeUnauthenticated, ErrorCodeForbidden, ErrorCodeForbiddenOrigin,
		ErrorCodeHostNotAllowed, ErrorCodeLocalSocketOnly, ErrorCodeNotFound, ErrorCodeMethodNotAllowed,
		ErrorCodeWaiterAttached, ErrorCodeSimulateMode, ErrorCodeIdempotencyKeyReused,
		ErrorCodeUnsupportedMediaType, ErrorCodeInternalError, ErrorCodeShuttingDown, ErrorCodeHeadUnreadable,
	}
	samples := map[string]ErrorEnvelope{}
	for _, code := range codes {
		samples[strings.ToLower(string(code))] = ErrorEnvelope{Error: code, Message: sampleErrorMessage}
	}
	return samples
}

func payloadTooLargeErrorSamples() map[string]PayloadTooLargeError {
	return map[string]PayloadTooLargeError{
		"over_the_route_limit": {
			Error:      ErrorCodePayloadTooLarge,
			Message:    sampleErrorMessage,
			LimitBytes: 64 << 10,
		},
	}
}

func snapshotSamples() map[string]Snapshot {
	servers, cards := serverMetaSamples(), taskCardSamples()
	return map[string]Snapshot{
		"empty": {Server: servers["simulate"], Repos: []Repo{}, Tasks: []TaskCard{}},
		"two_tasks": {
			Server: servers["live"],
			Repos:  []Repo{repoSamples()["registered"]},
			Tasks:  []TaskCard{cards["agent_attached"], cards["unmanaged"]},
		},
	}
}
