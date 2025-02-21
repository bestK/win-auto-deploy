# WIN-AUTO-DEPLOY

## 介绍

一个用于自动部署 Windows 应用的工具。

## 使用

wad -mode [deploy|server] -port [port] -conf [path]

-   mode: 运行模式，deploy 或 server
-   port: 端口号
-   conf: 配置文件路径

### 运行 deploy 模式

```bash
# 运行 deploy 模式，端口号为 8080 不指定配置文件，则默认以运行目录作为 default 根目录映射
wad -mode deploy -port 8080

# 等价于
wad -mode deploy -port 8080 -conf ./config.json

  #  "default": {
  #      "path": "$PWD",
  #      "name": "default"
  #  }
```

## 配置文件

配置文件是一个 json 文件，用于存储部署信息。

```json
{
    "server": {
        "port": 8080
    },
    "folder1": {
        "path": "C:\\Users\\Administrator\\Desktop\\test",
        "name": "test",
        "deploy-shell": "C:\\Users\\Administrator\\Desktop\\test\\deploy.bat"
    },
    "folder2": {
        "path": "C:\\Users\\Administrator\\Desktop\\test2",
        "name": "test2",
        "deploy-shell": "C:\\Users\\Administrator\\Desktop\\test2\\deploy.bat"
    }
}
```

### endpoint

-   /api/probe

    -   探测请求，用于探测 server 是否在线,返回 server 的配置信息
    -   返回：
        ```json
        {
            "status": "ok",
            "config": {
                "port": 8080,
                "default": {
                    "path": "$PWD",
                    "name": "default"
                }
            }
        }
        ```

-   /api/deploy

    -   部署请求，用于部署应用
    -   请求体：
        ```json
        {
            "name": "test"
        }
        ```

-   /api/upload/folder1
    -   上传请求，用于上传文件到指定文件夹
    -   请求体：
        ```json
        {
            "file": "test.txt"
        }
        ```
    -   返回：
        ```json
        {
            "status": "ok",
            "data": {
                "file": {
                    "name": "test.txt",
                    "hash": "1234567890"
                }
            }
        }
        ```

### 运行 default 模式

```bash
wad
```

1. 自动打开浏览器，
2. 点击右上角扫描按钮，扫描局域网中运行 server 模式的设备，点击对应的设备即可连接。读取配置文件，显示对应的文件夹。
3. 手动输入 server 的 ip 地址，点击连接按钮，连接到 server。
4. 选择目标机器文件夹
5. 上传要更新的 class jar 或其他文件
6. 点击部署按钮，部署文件

7. 生成 summary 文件，并保存到本地
