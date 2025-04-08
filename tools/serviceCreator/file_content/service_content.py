def service_define():
    return """type Service struct {
	name string
}
 
            """


def service_new(service_name):
    return f"""func New() Interface.IService {{
return &Service{{
	name: "service.{service_name}",
}}
}}
            """


class service_content:
    def __init__(self, service_name):
        self.service_name = service_name

    def structure_declare(self):
        return """type Service struct {
	name string
}
"""

    def service_new(self):
        return f"""func New() Interface.IService {{
return &Service{{
	name: "service.{self.service_name}",
}}
}}
            """

    def method_define(self):
        return """// API implements Interface.IService.
func (s *Service) API() Interface.APIList {
	return api.List()
}
// Name implements Interface.IService.
func (s *Service) Name() *string {
	return &s.name
}"""

    
    def write(self): 
        """
        write service content to file
        """
        from folders import folder_creator

        # create folder
        creator = folder_creator(self.service_name)
        creator.create()

        # create file
        with open(creator.service_folder() / "service.go", "w") as f:
            f.write(self.structure_declare())
            f.write(self.service_new())
            f.write(self.method_define())
            print(f"创建文件: {creator.service_folder() / 'service.go'}")