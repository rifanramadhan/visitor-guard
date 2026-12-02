package enums

const SuperAdminRoleID int64 = 1

const (
	DashboardView = "dashboard:view"
	VisitorView   = "visitor:view"
	VisitorUpdate = "visitor:update"
	VisitorExport = "visitor:export"
	ScanCreate    = "scan:create"
	UserView      = "user:view"
	UserCreate    = "user:create"
	UserUpdate    = "user:update"
	UserDelete    = "user:delete"
	RoleView      = "role:view"
	RoleCreate    = "role:create"
	RoleUpdate    = "role:update"
	RoleDelete    = "role:delete"
	AuditView     = "audit:view"
)

func AllPermissions() []string {
	return []string{
		DashboardView,
		VisitorView, VisitorUpdate, VisitorExport,
		ScanCreate,
		UserView, UserCreate, UserUpdate, UserDelete,
		RoleView, RoleCreate, RoleUpdate, RoleDelete,
		AuditView,
	}
}
