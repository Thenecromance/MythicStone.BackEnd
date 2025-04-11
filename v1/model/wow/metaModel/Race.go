package metaModel

type Class struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Specialization struct {
	SpecializationId int    `json:"id"`
	Name             string `json:"name"`
}

type Race struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
