package blizzardModule

import "fmt"

type Specialization struct{}

func (Specialization) Index() []byte {
	path := "specialization/index"
	nspc := "static"
	return requestHandler(path, nspc)
}

func (Specialization) Specialization(id int) []byte {
	path := fmt.Sprintf("specialization/%d", id)
	nspc := "static"
	return requestHandler(path, nspc)
}
