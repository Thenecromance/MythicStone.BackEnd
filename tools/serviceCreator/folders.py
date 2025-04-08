from pathlib import Path


class folder_creator:

    _folder = Path("../../v2/")
    _name = ""
    _is_service = True

    def __init__(self, name, is_service=True):
        self._name = name
        self._is_service = is_service
        pass

    def target_folder(self):
        return self._folder / self._name

    def service_folder(self) -> Path:
        return self._folder / "services" / self._name

    def module_folder(self) -> Path:
        return self._folder / "modules" / self._name

    def api_folder(self) -> Path:
        return self.service_folder() / "api"

    def logic_folder(self) -> Path:
        return self.service_folder() / "logic"

    def create_folder(self, folder):
        """
        create a folder
        """
        if not folder.exists():
            folder.mkdir(parents=True, exist_ok=True)
            print(f"创建文件夹: {folder}")
        else:
            print(f"文件夹已存在: {folder}")

    def create_service(self):
        self.create_folder(self.service_folder())
        self.create_folder(self.api_folder())
        self.create_folder(self.logic_folder())

    def create_module(self):
        self.create_folder(self.module_folder())

    def create(self):
        if self._is_service:
            self.create_service()
        else:
            self.create_module()
        pass
