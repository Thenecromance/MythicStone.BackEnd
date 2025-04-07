package ratedClient

type clientFactory struct {
}

//
//func (cf *clientFactory) Do(req *http.Request) (resp *http.Response, err error) {}

func (cf *clientFactory) Client(limitType int) *safeClient {
	/*if limitType >= Count {
		return clis[UnLimited]
	}
	return clis[limitType]*/
}
