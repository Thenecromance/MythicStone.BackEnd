package Interface

type IModule interface {
	Initializer

	Meta() MetaData

	Name() string

	//start up the module (e.g. cron job or file watcher)
	//when the Core start to run, system will auto process this code just like (e.g. go IModule.Run())
	Run() error
}
