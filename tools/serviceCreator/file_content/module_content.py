class module_content: 
    
    def __init__(self, module_name, module_folder):
        self.module_name = module_name
        self.module_folder = module_folder
        pass
    
    def header_(self):
        return f"""
/// Auto-generated file
package {self.module_name}
"""