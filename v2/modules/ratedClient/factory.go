package ratedClient

type clientFactory struct {
}

func (cf *clientFactory) Client(limitType int) *safeClient {
	/*if limitType >= Count {
		return clis[UnLimited]
	}
	return clis[limitType]*/
}
