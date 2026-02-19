package constants

const (
	APIStatusSuccess              = "00"
	APIStatusOnProcess            = "01"
	APIStatusFailed               = "05"
	APIStatusGeneralError         = "99"
	APIStatusInvalidRequestFormat = "400"
	APIStatusUnauthorized         = "401"
	APIStatusForbidden            = "403"
	APIStatusConflict             = "409"
	APIStatusDataNotFound         = "404"
)

const (
	APIMessageSuccess              = "Success"
	APIMessageOnProcess            = "Transaction is being process"
	APIMessageFailed               = "Something went wrong"
	APIMessageInvalidRequestFormat = "Invalid Request Format"
	APIMessageUnauthorized         = "Unauthorized"
	APIMessageForbidden            = "Forbidden"
	APIMessageConflict             = "Conflict"
	APIMessageInvalidAccount       = "Invalid Account"
	APIMessageNotFound             = "No Data"
)

type DefaultResponse struct {
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Data    any      `json:"data"`
	Errors  []string `json:"errors"`
}

func CreateResponse(status string, message string, data any) (response DefaultResponse) {
	response = DefaultResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}

	return
}

func CreateErrorResponse(status, message string, errors []error) (response DefaultResponse) {
	if message == "" {
		message = APIMessageFailed
	}

	errorMessages := make([]string, len(errors))
	for i := range errors {
		errorMessages[i] = errors[i].Error()
	}
	if len(errorMessages) < 1 {
		errorMessages = nil
	}

	response = DefaultResponse{
		Status:  status,
		Message: message,
		Data:    nil,
		Errors:  errorMessages,
	}
	return
}
