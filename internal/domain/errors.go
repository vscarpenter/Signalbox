package domain

// ErrorCode says what went wrong. A client branches on it and never on the
// message. The table in tasks/wire-contract-v1/routes.md says when each code is
// sent, and with which status.
type ErrorCode string

const (
	ErrorCodeInvalidJSON             ErrorCode = "INVALID_JSON"
	ErrorCodeValidationFailed        ErrorCode = "VALIDATION_FAILED"
	ErrorCodeUnauthenticated         ErrorCode = "UNAUTHENTICATED"
	ErrorCodeForbidden               ErrorCode = "FORBIDDEN"
	ErrorCodeForbiddenOrigin         ErrorCode = "FORBIDDEN_ORIGIN"
	ErrorCodeHostNotAllowed          ErrorCode = "HOST_NOT_ALLOWED"
	ErrorCodeLocalSocketOnly         ErrorCode = "LOCAL_SOCKET_ONLY"
	ErrorCodeNotFound                ErrorCode = "NOT_FOUND"
	ErrorCodeMethodNotAllowed        ErrorCode = "METHOD_NOT_ALLOWED"
	ErrorCodeHeadSHAMismatch         ErrorCode = "HEAD_SHA_MISMATCH"
	ErrorCodeEscalationNotOpen       ErrorCode = "ESCALATION_NOT_OPEN"
	ErrorCodeEscalationNotResolvable ErrorCode = "ESCALATION_NOT_RESOLVABLE"
	ErrorCodeMergeGateBlocked        ErrorCode = "MERGE_GATE_BLOCKED"
	ErrorCodeScopeFrozen             ErrorCode = "SCOPE_FROZEN"
	ErrorCodeControlSequenceStale    ErrorCode = "CONTROL_SEQUENCE_STALE"
	ErrorCodeActionNotSupported      ErrorCode = "ACTION_NOT_SUPPORTED"
	ErrorCodePreconditionRefused     ErrorCode = "PRECONDITION_REFUSED"
	ErrorCodeWaiterAttached          ErrorCode = "WAITER_ATTACHED"
	ErrorCodeRepoNotRegistered       ErrorCode = "REPO_NOT_REGISTERED"
	ErrorCodeSimulateMode            ErrorCode = "SIMULATE_MODE"
	ErrorCodeIdempotencyKeyReused    ErrorCode = "IDEMPOTENCY_KEY_REUSED"
	ErrorCodePayloadTooLarge         ErrorCode = "PAYLOAD_TOO_LARGE"
	ErrorCodeUnsupportedMediaType    ErrorCode = "UNSUPPORTED_MEDIA_TYPE"
	ErrorCodeInternalError           ErrorCode = "INTERNAL_ERROR"
	ErrorCodeShuttingDown            ErrorCode = "SHUTTING_DOWN"
	ErrorCodeHeadUnreadable          ErrorCode = "HEAD_UNREADABLE"
)

// ErrorEnvelope is the body of every error answer whose code has no members of
// its own.
//
// A code with more members has a type of its own, named after the code. It
// repeats the two members here and embeds nothing, so that its fields are all
// of its members. Of these types only PayloadTooLargeError exists yet.
type ErrorEnvelope struct {
	Error   ErrorCode `json:"error"`
	Message string    `json:"message"` // one sentence for a person, without anything secret
}

// PayloadTooLargeError is the body of an answer with the code
// PAYLOAD_TOO_LARGE.
type PayloadTooLargeError struct {
	Error      ErrorCode `json:"error"`
	Message    string    `json:"message"`
	LimitBytes int64     `json:"limitBytes"` // the largest body that the route takes
}
