package exitcodes

const (
	Success          = 0
	BuildFailure     = 10
	DeployFailure    = 20
	AuthFailure      = 30
	PermissionDenied = 31
	ValidationError  = 40
	NetworkError     = 50
	TLSError         = 51
	Timeout          = 60
	Unknown          = 90
)
