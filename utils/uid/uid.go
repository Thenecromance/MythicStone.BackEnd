package uid

import uuid "github.com/satori/go.uuid"

func NewUID() string {
	return uuid.NewV4().String()
}
