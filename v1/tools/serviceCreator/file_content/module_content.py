class module_content:

    def __init__(self, module_name, module_folder):
        self.module_name = module_name
        self.module_folder = module_folder
        pass

    def header_(self):
        return f"""
/// Auto-generated file
package {self.module_name}Module
"""

    def imports(self):
        return f"""
import (
    "MythicStone/v1/v2/Interface"
)
"""

    def module_define(self):
        return """
type Module struct {
	meta Interface.MetaData
	// add your module specific fields here
}
"""

    def methods(self):
        return """
// Meta implements Interface.IModule.
func (m *Module) Meta() Interface.MetaData {
	return m.meta
}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	return m.Meta().Name
}

// Run implements Interface.IModule.
func (m *Module) Run() error {
	// if module need to run in a single thread(goroutine)
	// put it here
	return nil
}
"""

    def module_new(self):
        return f"""
func New() Interface.IModule {{
	return &Module{{
		meta: Interface.MetaData{{
			Name: "module.{self.module_name}",
			Desc: "add your module description here",
		}},
	}}
}}
"""

    def write(self):
        # create file
        with open(self.module_folder / "module.go", "w") as f:
            f.write(self.header_())
            f.write(self.imports())
            f.write(self.module_define())
            f.write(self.methods())
            f.write(self.module_new())
            print(f"创建文件: {self.module_folder / 'service.go'}")
