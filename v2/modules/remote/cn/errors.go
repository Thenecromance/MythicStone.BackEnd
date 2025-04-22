package cnModule

import "errors"

var (
	TokenRequiredError = errors.New("netease token is empty , Search method could not be used")
	ArgsMissingError   = errors.New("args is empty , Search method could not be used")
)
