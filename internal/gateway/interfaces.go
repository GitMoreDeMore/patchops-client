package gateway

// Checker is the interface satisfied by *Gateway.
// Consumers accept Checker so tests can substitute mock implementations.
type Checker interface {
	Check(service, action string) error
	CheckAndReport(service, action string) bool
	LogAudit(service, action string, allowed bool, ctx string)
	GetConfig() AllowedActions
	Reload() error
	Toggle(service, action string, enabled bool) error
	GetAuditLog(limit int) ([]AuditEntry, error)
	AddSessionOverride(service, action string)
	RemoveSessionOverride(service, action string)
}

// Compile-time check: *Gateway satisfies Checker.
var _ Checker = (*Gateway)(nil)
