package cnModule

import "errors"

var (
	ErrorTokenRequired  = errors.New("netease token is empty , Search method could not be used")
	ErrorArgsMissing    = errors.New("args is empty , Search method could not be used")
	ErrorResponseBufNil = errors.New("response buf is nil, please check your request")

	ErrorResponseNotFound    = errors.New("response not found, please check your request")
	ErrorResponseCodeNotZero = errors.New("response code is not zero, please check your request")
	ErrorRoleNotAllowed      = errors.New("role is not allowed to show, please check your request")
)
