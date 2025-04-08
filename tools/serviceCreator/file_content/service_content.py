class service_content:
    """service.go content writer

    Args:
        content_header (_type_): none
    """

    def __init__(self, service_name, service_folder):
        self.service_name = service_name
        self.service_folder = service_folder

    def header_(self):
        """
        generate service content
        """
        return f"""
/// Auto-generated file 
package {self.service_name}
"""

    def imports(self):
        return f"""
import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/services/{self.service_name}/api"
)
"""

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
        # create file
        with open(self.service_folder / "service.go", "w") as f:
            f.write(self.header_())
            f.write(self.imports())
            f.write(self.structure_declare())
            f.write(self.service_new())
            f.write(self.method_define())
            print(f"创建文件: {self.service_folder / 'service.go'}")
