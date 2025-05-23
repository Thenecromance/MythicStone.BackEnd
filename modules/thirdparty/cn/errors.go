package cnModule

import "errors"

var (
	ErrorTokenRequired  = errors.New("netease token is empty , Search method could not be used")
	ErrorArgsMissing    = errors.New("args is empty , Search method could not be used")
	ErrorResponseBufNil = errors.New("response buf is nil, please check your request")
)
