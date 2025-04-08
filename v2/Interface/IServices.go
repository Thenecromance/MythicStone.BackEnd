package Interface

type IService interface {
	Meta() MetaData
	Name() string
	API() APIList
}
