package Interface

type Server interface {

	//Run Start the server with the specified port
	Run(port int) error
}
