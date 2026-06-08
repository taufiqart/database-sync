package errors

// Domain-specific error variables for sync job operations.
// Uses AppError from errors.go (Code = HTTP status, Message = description).
var (
	ErrConnectionNotAccessible = &AppError{Code: 400, Message: "Source or destination connection not found"}
	ErrInvalidSchedule         = &AppError{Code: 400, Message: "Invalid schedule configuration"}
	ErrJobNotActive            = &AppError{Code: 400, Message: "Job is not active"}
	ErrExecutionNotCancellable = &AppError{Code: 400, Message: "Execution cannot be cancelled in its current state"}
	ErrDeleteConfirmation      = &AppError{Code: 400, Message: "Confirmation required. Set confirm=true to delete"}
	ErrJobNameConflict         = &AppError{Code: 409, Message: "A job with this name already exists"}
)
