def api_header():
    return """package api
import "MythicStone/v1/v2/Interface"
// each service's router will be registered here
var entries = make(Interface.APIList, 0)
func List() Interface.APIList {
    return entries
}
    """


class api_content:
    def __init__(self, folder_path):
        self.folder_path = folder_path
        pass

    def header_(self):
        return """
package api
        """

    def import_(self):
        return """
import "MythicStone/v1/v2/Interface"
        """

    def var(self):
        return """
// each service's router will be registered here
var entries = make(Interface.APIList, 0)
        """

    def methods(self):
        return """
/// all registered api will be returned from here
func List() Interface.APIList {
    return entries
}
        """

    def write(self):
        """
        write service content to file
        """
        # create file
        with open(self.folder_path / "entry.go", "w") as f:
            f.write(self.header_())
            f.write(self.import_())
            f.write(self.var())
            f.write(self.methods())
            print(f"创建文件: {self.folder_path / 'api.go'}")
