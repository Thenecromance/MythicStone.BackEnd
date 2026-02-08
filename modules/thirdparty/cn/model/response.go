package responseModel

type ResponseCode struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *ResponseCode) IsSuccess() bool {
	return c.Code == 0
}

func (c *ResponseCode) Error() string {
	return c.Message
}
