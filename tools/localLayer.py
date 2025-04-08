# #!/usr/bin/env python3
# import argparse
# from pathlib import Path


# def generate_go_files(filename):
#     # 验证文件名格式
#     if not filename.endswith(".go"):
#         raise ValueError("文件名必须以.go结尾")

#     # 定义目标目录结构
#     base_dir = Path("storage/locals")
#     dir_structure = {
#         base_dir: "locals",
#         base_dir / "db": "db",
#         base_dir / "cache": "cache"
#     }

#     # 创建目录结构
#     for directory in dir_structure.keys():
#         directory.mkdir(parents=True, exist_ok=True)

#     # 生成文件
#     for directory, package_name in dir_structure.items():
#         file_path = directory / filename
#         content = f"package {package_name}\n\n// Auto-generated file - DO NOT EDIT\n"

#         with open(file_path, "w") as f:
#             f.write(content)
#         print(f"生成文件: {file_path}")


# def main():
#     parser = argparse.ArgumentParser(
#         description="自动生成Go项目基础结构文件",
#         epilog="示例: python3 script.py -f=a.go")
#     parser.add_argument(
#         "-f",
#         required=True)

#     args = parser.parse_args()

#     try:
#         generate_go_files(arg   s.filename)
#         print("文件生成完成！")
#     except Exception as e:
#         print(f"错误: {str(e)}")
#         exit(1)


# if __name__ == "__main__":
#     main()
