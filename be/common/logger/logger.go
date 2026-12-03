package logger

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/diode"
)

var initZerologOnce sync.Once

func initGlobalZerologFormat() {
	initZerologOnce.Do(func() {
		zerolog.TimestampFieldName = "timestamp"
		zerolog.TimeFieldFormat = time.RFC3339Nano
		zerolog.TimestampFunc = func() time.Time { return time.Now().UTC() }
		zerolog.LevelFieldMarshalFunc = func(l zerolog.Level) string {
			return strings.ToUpper(l.String())
		}
	})
}

// Logger is the standardized structured logger shared across all microservices.
type Logger struct {
	zl          zerolog.Logger
	syncZl      zerolog.Logger
	maxFieldLen int
	closer      io.Closer
}

// New initializes a standardized JSON Logger writing to stdout (or pretty console in dev).
func New(cfg Config) *Logger {
	return NewWithWriter(cfg, os.Stdout)
}

// NewWithWriter initializes a standardized Logger writing to the provided io.Writer (useful for tests).
func NewWithWriter(cfg Config, out io.Writer) *Logger {
	initGlobalZerologFormat()

	if out == nil {
		out = os.Stdout
	}

	service := strings.TrimSpace(cfg.Service)
	if service == "" {
		service = "unknown-service"
	}
	env := strings.TrimSpace(cfg.Environment)
	if env == "" {
		env = "development"
	}
	version := strings.TrimSpace(cfg.Version)
	if version == "" {
		version = "v1.0.0"
	}
	maxFieldLen := cfg.MaxFieldLength
	if maxFieldLen <= 0 {
		maxFieldLen = DefaultMaxFieldLength
	}

	lvl, err := zerolog.ParseLevel(strings.ToLower(strings.TrimSpace(cfg.Level)))
	if err != nil || lvl == zerolog.NoLevel {
		lvl = zerolog.InfoLevel
	}

	var baseOut io.Writer = out
	if cfg.Pretty {
		baseOut = zerolog.ConsoleWriter{
			Out:        out,
			TimeFormat: time.RFC3339,
		}
	}

	syncLogger := zerolog.New(baseOut).
		Level(lvl).
		With().
		Timestamp().
		Str(FieldService, service).
		Str(FieldEnvironment, env).
		Str(FieldVersion, version).
		Logger()

	asyncLogger := syncLogger
	var closer io.Closer
	if cfg.Async && !cfg.Pretty {
		bufSize := cfg.BufferSize
		if bufSize <= 0 {
			bufSize = 1024
		}
		dw := diode.NewWriter(baseOut, bufSize, 10*time.Millisecond, nil)
		closer = &diodeCloser{w: dw}
		asyncLogger = zerolog.New(dw).
			Level(lvl).
			With().
			Timestamp().
			Str(FieldService, service).
			Str(FieldEnvironment, env).
			Str(FieldVersion, version).
			Logger()
	}

	return &Logger{
		zl:          asyncLogger,
		syncZl:      syncLogger,
		maxFieldLen: maxFieldLen,
		closer:      closer,
	}
}

type diodeCloser struct {
	w diode.Writer
}

func (d *diodeCloser) Close() error {
	d.w.Close()
	return nil
}

// Nop returns a no-op Logger safe for tests.
func Nop() *Logger {
	initGlobalZerologFormat()
	nop := zerolog.Nop()
	return &Logger{
		zl:          nop,
		syncZl:      nop,
		maxFieldLen: DefaultMaxFieldLength,
	}
}

// Close flushes buffered async logs if Async mode is enabled.
func (l *Logger) Close() error {
	if l != nil && l.closer != nil {
		return l.closer.Close()
	}
	return nil
}

// Zerolog returns a pointer to the underlying zerolog.Logger for interoperability.
func (l *Logger) Zerolog() *zerolog.Logger {
	if l == nil {
		nop := zerolog.Nop()
		return &nop
	}
	return &l.zl
}

// Debug logs detailed diagnostic information (APPLICATION).
func (l *Logger) Debug(ctx context.Context, msg string, metadata ...Fields) {
	if l == nil {
		return
	}
	ev := l.zl.Debug()
	l.enrichBase(ctx, ev, LogTypeApplication, mergeFields(metadata...))
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// Info logs normal operational events (APPLICATION).
func (l *Logger) Info(ctx context.Context, msg string, metadata ...Fields) {
	if l == nil {
		return
	}
	ev := l.zl.Info()
	l.enrichBase(ctx, ev, LogTypeApplication, mergeFields(metadata...))
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// Warn logs recoverable anomalies or unexpected client/system states (APPLICATION).
func (l *Logger) Warn(ctx context.Context, msg string, metadata ...Fields) {
	if l == nil {
		return
	}
	ev := l.zl.Warn()
	l.enrichBase(ctx, ev, LogTypeApplication, mergeFields(metadata...))
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// Error logs a failed technical operation with a standardized error object (ERROR).
func (l *Logger) Error(ctx context.Context, code string, err error, msg string, metadata ...Fields) {
	if l == nil {
		return
	}
	// Audit/Error durability: write errors through syncZl so they are not dropped on crash.
	ev := l.syncZl.Error()
	l.enrichBase(ctx, ev, LogTypeError, mergeFields(metadata...))

	errMsg := ""
	if err != nil {
		errMsg = TruncateString(err.Error(), l.maxFieldLen)
	}
	if code == "" {
		code = "INTERNAL_ERROR"
	}
	if code != "" || errMsg != "" {
		ev.Interface(FieldError, ErrorDetail{
			Code:    code,
			Message: errMsg,
		})
	}
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// Fatal logs an unrecoverable startup/runtime failure and terminates the process (ERROR).
func (l *Logger) Fatal(ctx context.Context, code string, err error, msg string, metadata ...Fields) {
	if l == nil {
		os.Exit(1)
	}
	ev := l.syncZl.Fatal()
	l.enrichBase(ctx, ev, LogTypeError, mergeFields(metadata...))

	errMsg := ""
	if err != nil {
		errMsg = TruncateString(err.Error(), l.maxFieldLen)
	}
	if code == "" {
		code = "FATAL_ERROR"
	}
	ev.Interface(FieldError, ErrorDetail{
		Code:    code,
		Message: errMsg,
	})
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// Access logs an incoming HTTP or gRPC request (ACCESS).
func (l *Logger) Access(ctx context.Context, params AccessLogParams) {
	if l == nil {
		return
	}
	var ev *zerolog.Event
	switch {
	case params.StatusCode >= 500:
		ev = l.zl.Error()
	case params.StatusCode >= 400:
		ev = l.zl.Warn()
	default:
		ev = l.zl.Info()
	}

	l.enrichBase(ctx, ev, LogTypeAccess, params.Metadata)
	if params.Protocol != "" {
		ev.Str(FieldProtocol, params.Protocol)
	}
	if params.Method != "" {
		ev.Str(FieldMethod, params.Method)
	}
	if params.Path != "" {
		ev.Str(FieldPath, TruncateString(params.Path, l.maxFieldLen))
	}
	if params.StatusCode > 0 {
		ev.Int(FieldStatusCode, params.StatusCode)
	}
	ev.Int64(FieldDurationMS, params.DurationMS)
	if params.ClientIP != "" {
		ev.Str(FieldClientIP, params.ClientIP)
	}
	ev.Msg("Request completed")
}

// Audit logs user/actor actions on domain resources (AUDIT). Written synchronously for durability.
func (l *Logger) Audit(ctx context.Context, params AuditLogParams) {
	if l == nil {
		return
	}
	ev := l.syncZl.Info()
	l.enrichBase(ctx, ev, LogTypeAudit, params.Metadata)

	actorID := params.ActorID
	if actorID == "" {
		actorID = GetUserID(ctx)
	}
	if actorID != "" {
		ev.Str(FieldActorID, actorID)
	}
	if params.Action != "" {
		ev.Str(FieldAction, params.Action)
	}
	if params.Resource != "" {
		ev.Str(FieldResource, params.Resource)
	}
	if params.ResourceID != "" {
		ev.Str(FieldResourceID, params.ResourceID)
	}
	if params.Outcome != "" {
		ev.Str(FieldOutcome, params.Outcome)
	}
	msg := params.Message
	if msg == "" {
		msg = params.Action
	}
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// BusinessEvent logs a domain milestone event (BUSINESS_EVENT). Written synchronously for durability.
func (l *Logger) BusinessEvent(ctx context.Context, eventName string, msg string, metadata ...Fields) {
	if l == nil {
		return
	}
	ev := l.syncZl.Info()
	l.enrichBase(ctx, ev, LogTypeBusinessEvent, mergeFields(metadata...))
	if eventName != "" {
		ev.Str(FieldEventName, eventName)
	}
	if msg == "" {
		msg = eventName
	}
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

// Security logs authentication, authorization, or abuse-prevention events (SECURITY).
func (l *Logger) Security(ctx context.Context, eventName string, msg string, metadata ...Fields) {
	if l == nil {
		return
	}
	ev := l.syncZl.Warn()
	l.enrichBase(ctx, ev, LogTypeSecurity, mergeFields(metadata...))
	if eventName != "" {
		ev.Str(FieldEventName, eventName)
	}
	ev.Msg(TruncateString(msg, l.maxFieldLen))
}

func (l *Logger) enrichBase(ctx context.Context, ev *zerolog.Event, logType LogType, metadata Fields) {
	ev.Str(FieldLogType, string(logType))
	if reqID := GetRequestID(ctx); reqID != "" {
		ev.Str(FieldRequestID, reqID)
	}
	if corrID := GetCorrelationID(ctx); corrID != "" {
		ev.Str(FieldCorrelationID, corrID)
	}
	if userID := GetUserID(ctx); userID != "" {
		ev.Str(FieldUserID, userID)
	}
	if len(metadata) > 0 {
		sanitized := SanitizeMap(metadata, l.maxFieldLen)
		if len(sanitized) > 0 {
			ev.Interface(FieldMetadata, sanitized)
		}
	}
}

func mergeFields(sets ...Fields) Fields {
	if len(sets) == 0 {
		return nil
	}
	total := 0
	for _, s := range sets {
		total += len(s)
	}
	if total == 0 {
		return nil
	}
	out := make(Fields, total)
	for _, s := range sets {
		for k, v := range s {
			out[k] = v
		}
	}
	return out
}
