#!/usr/bin/env python3
# coding=utf-8
import argparse

from file_content.service_content import service_content
from file_content.api_content import api_content
from folders import folder_creator
from file_content.module_content import module_content


def generate_service(name):
    """
    generate service
    """

    # create folder
    creator = folder_creator(name)
    creator.create()

    content = service_content(name, creator.service_folder())
    content.write()

    _api = api_content(creator.api_folder())
    _api.write()

    # create file
    # with open(creator.service_folder() / "service.go", "w") as f:
    #     f.write(file_header(name))
    #     f.write(file_import(name))
    #     f.write(service_define())
    #     f.write(service_new(name))
    #     print(f"创建文件: {creator.service_folder() / 'service.go'}")


def generate_module(name):
    creator = folder_creator(name, False)
    creator.create()

    content = module_content(name, creator.module_folder())
    content.write()
    pass


def main():
    parser = argparse.ArgumentParser(
        description="service auto generator",
        epilog="example: python3 service.py -s=demo",
    )
    parser.add_argument(
        "-s", required=False, help="service name, default is demoservice"
    )
    parser.add_argument("-m", required=False, help="module name, default is demoModule")
    args = parser.parse_args()

    try:
        if args.m is not None:
            generate_module(args.m)
        if args.s is not None:
            generate_service(args.s)
    except Exception as e:
        print(f"error: {str(e)}")
        exit(1)


if __name__ == "__main__":
    main()
