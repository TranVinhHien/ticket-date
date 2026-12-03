package constants

// Standard HTTP Header and Context key names used across microservices.
const (
	HeaderRequestID     = "X-Request-ID"
	HeaderCorrelationID = "X-Correlation-ID"
	HeaderUserID        = "X-User-ID"
	HeaderUserEmail     = "X-User-Email"
	HeaderUserRoles     = "X-User-Roles"
	HeaderAuthorization = "Authorization"
	HeaderContentType   = "Content-Type"
)

// Common role names.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// Auth header prefixes.
const (
	BearerPrefix = "Bearer"
)
