package logger

// LogType classifies the semantic purpose of a log record.
type LogType string

const (
	LogTypeApplication   LogType = "APPLICATION"
	LogTypeError         LogType = "ERROR"
	LogTypeAccess        LogType = "ACCESS"
	LogTypeAudit         LogType = "AUDIT"
	LogTypeBusinessEvent LogType = "BUSINESS_EVENT"
	LogTypeSecurity      LogType = "SECURITY"
)

// Level represents standardized uppercase log levels.
type Level string

const (
	LevelDebug Level = "DEBUG"
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
	LevelFatal Level = "FATAL"
)

// Standardized JSON log field keys.
const (
	FieldLogType       = "log_type"
	FieldService       = "service"
	FieldEnvironment   = "environment"
	FieldVersion       = "version"
	FieldRequestID     = "request_id"
	FieldCorrelationID = "correlation_id"
	FieldUserID        = "user_id"
	FieldError         = "error"
	FieldMetadata      = "metadata"
	FieldProtocol      = "protocol"
	FieldMethod        = "method"
	FieldPath          = "path"
	FieldStatusCode    = "status_code"
	FieldDurationMS    = "duration_ms"
	FieldClientIP      = "client_ip"
	FieldActorID       = "actor_id"
	FieldAction        = "action"
	FieldResource      = "resource"
	FieldResourceID    = "resource_id"
	FieldOutcome       = "outcome"
	FieldEventName     = "event_name"
)

// Standard transport protocol labels.
const (
	ProtocolHTTP = "http"
	ProtocolGRPC = "grpc"
)

// Fields represents optional structured metadata attached to a log entry.
type Fields = map[string]any

// Config configures the shared microservice logger.
type Config struct {
	Service        string
	Environment    string
	Version        string
	Level          string
	Pretty         bool
	Async          bool
	BufferSize     int
	MaxFieldLength int
}

// ErrorDetail represents the standardized nested error object in JSON logs.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// AccessLogParams contains HTTP/gRPC access log attributes.
type AccessLogParams struct {
	Method     string
	Path       string
	StatusCode int
	DurationMS int64
	ClientIP   string
	Protocol   string
	Metadata   Fields
}

// AuditLogParams contains user/system audit trail attributes.
type AuditLogParams struct {
	Action     string
	Resource   string
	ResourceID string
	ActorID    string
	Outcome    string
	Message    string
	Metadata   Fields
}
