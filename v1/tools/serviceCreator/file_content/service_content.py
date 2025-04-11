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
        return f"""// Auto-generated file 
package {self.service_name}service
"""

    def imports(self):
        return f"""
import (
	"MythicStone/v1/v2/Interface"
	"MythicStone/v1/v2/services/{self.service_name}/api"
)
"""

    def structure_declare(self):
        return """
    
type Service struct {
		meta Interface.MetaData
}
"""

    def service_new(self):
        return f"""
func New() Interface.IService {{
    return &Service{{
    	meta:Interface.MetaData{{
			Name: "service.{self.service_name}",
            Desc: "add description here",
		}},
    }}
}}
            """

    def method_define(self):
        return """

// Meta implements Interface.IService.
func (s *Service) Meta() Interface.MetaData {
	return s.meta
}

// API implements Interface.IService.
func (s *Service) API() Interface.APIList {
	return api.List()
}

// Name implements Interface.IService.
func (s *Service) Name() string {
	return s.meta.Name
}
"""

    def write(self):
        """
        write service content to file
        """
        # create file
        with open(self.service_folder / "service.go", "w") as f:
            f.write(self.header_())
            f.write(self.imports())
            f.write(self.structure_declare())
            f.write(self.method_define())
            f.write(self.service_new())
            print(f"创建文件: {self.service_folder / 'service.go'}")
