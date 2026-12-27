package domain

import (
	"encoding/json/jsontext"
	"reflect"
)

// WireRegistry lists the types that can be in the JSON of the contract. The
// TypeScript types are generated from it, and the golden files are the JSON of
// its samples. The name of a type on the wire side is the name of its Go type.
type WireRegistry struct {
	Primitives []WirePrimitive
	Enums      []WireEnum
	Structs    []WireStruct
}

// WirePrimitive is a type that is one JSON string or number. The Go kind does
// not tell which: a Timestamp is a struct and encodes as a string.
type WirePrimitive struct {
	Type reflect.Type
	Kind jsontext.Kind // jsontext.KindString or jsontext.KindNumber
}

// WireEnum is a string type with a fixed list of values.
type WireEnum struct {
	Type   reflect.Type
	Values []string // in the order of the wire spec
}

// WireStruct is a type that is a JSON object.
type WireStruct struct {
	Type    reflect.Type
	Samples map[string]any // values of Type; the key is a part of the name of the golden file
}

// WireContract returns the registry of every type that is on the wire.
func WireContract() WireRegistry {
	return WireRegistry{
		Primitives: []WirePrimitive{
			{reflect.TypeFor[RepoID](), jsontext.KindString},
			{reflect.TypeFor[TaskID](), jsontext.KindString},
			{reflect.TypeFor[SessionID](), jsontext.KindString},
			{reflect.TypeFor[CheckID](), jsontext.KindString},
			{reflect.TypeFor[EscalationID](), jsontext.KindString},
			{reflect.TypeFor[HoldID](), jsontext.KindString},
			{reflect.TypeFor[EventID](), jsontext.KindString},
			{reflect.TypeFor[CommandID](), jsontext.KindString},
			{reflect.TypeFor[Timestamp](), jsontext.KindString},
			{reflect.TypeFor[Date](), jsontext.KindString},
			{reflect.TypeFor[MicroUSD](), jsontext.KindNumber},
		},
		Enums: wireEnums(),
		Structs: []WireStruct{
			wireStruct(serverMetaSamples()),
			wireStruct(repoSamples()),
			wireStruct(taskCardSamples()),
			wireStruct(agentIdentitySamples()),
			wireStruct(costSamples()),
			wireStruct(tokenCountsSamples()),
			wireStruct(snapshotSamples()),
			wireStruct(keepAliveSamples()),
			wireStruct(errorEnvelopeSamples()),
			wireStruct(payloadTooLargeErrorSamples()),
		},
	}
}

func wireEnums() []WireEnum {
	return []WireEnum{
		wireEnum(TaskStageQueued, TaskStageWorking, TaskStageNeedsYou, TaskStageInReview,
			TaskStageDone, TaskStageFailed, TaskStageCanceled),
		wireEnum(ServerModeLive, ServerModeSimulate),
		wireEnum(CostSourceNone, CostSourceRunnerReported, CostSourceTranscriptEstimate, CostSourceSimulator),
		wireEnum(StreamEventNameSnapshot, StreamEventNameRepo, StreamEventNameRepoHealth, StreamEventNameTask,
			StreamEventNameEscalation, StreamEventNameTimelineEvent, StreamEventNameFreeze, StreamEventNameMetrics,
			StreamEventNameKeepAlive),
		wireEnum(ErrorCodeInvalidJSON, ErrorCodeValidationFailed, ErrorCodeUnauthenticated, ErrorCodeForbidden,
			ErrorCodeForbiddenOrigin, ErrorCodeHostNotAllowed, ErrorCodeLocalSocketOnly, ErrorCodeNotFound,
			ErrorCodeMethodNotAllowed, ErrorCodeHeadSHAMismatch, ErrorCodeEscalationNotOpen,
			ErrorCodeEscalationNotResolvable, ErrorCodeMergeGateBlocked, ErrorCodeScopeFrozen,
			ErrorCodeControlSequenceStale, ErrorCodeActionNotSupported, ErrorCodePreconditionRefused,
			ErrorCodeWaiterAttached, ErrorCodeRepoNotRegistered, ErrorCodeSimulateMode, ErrorCodeIdempotencyKeyReused,
			ErrorCodePayloadTooLarge, ErrorCodeUnsupportedMediaType, ErrorCodeInternalError, ErrorCodeShuttingDown,
			ErrorCodeHeadUnreadable),
	}
}

func wireEnum[T ~string](values ...T) WireEnum {
	enum := WireEnum{Type: reflect.TypeFor[T]()}
	for _, value := range values {
		enum.Values = append(enum.Values, string(value))
	}
	return enum
}

func wireStruct[T any](samples map[string]T) WireStruct {
	entry := WireStruct{Type: reflect.TypeFor[T](), Samples: map[string]any{}}
	for name, sample := range samples {
		entry.Samples[name] = sample
	}
	return entry
}
