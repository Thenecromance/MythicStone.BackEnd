#!/usr/bin/env python3
# coding=utf-8


import argparse
from pathlib import Path


def generate_service(name):
    """
    generate service
    """
    from folders import folder_creator

    # create folder
    creator = folder_creator(name)
    creator.create()

    # create file
    # with open(creator.service_folder() / "service.go", "w") as f:
    #     f.write(file_header(name))
    #     f.write(file_import(name))
    #     f.write(service_define())
    #     f.write(service_new(name))
    #     print(f"创建文件: {creator.service_folder() / 'service.go'}")

def main():
    parser = argparse.ArgumentParser(
        description="service auto generator",
        epilog="example: python3 service.py -s=demo")
    parser.add_argument(
        "-s",
        required=False,
        help="service name, default is demoservice")
    parser.add_argument(
        "-m", 
        required=False,
        help="module name, default is demoModule")
    args = parser.parse_args()

    try:
        generate_service(args.s if args.s else "demoService")
    except Exception as e:
        print(f"error: {str(e)}")
        exit(1)

if __name__ == "__main__":
    main()