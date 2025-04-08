package Interface

type IService interface {
	Initializer
	Meta() MetaData
	Name() string
	API() APIList
}
