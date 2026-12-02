gobuild
[![Go version](https://img.shields.io/badge/Go-1.17-brightgreen.svg?style=flat)](https://golang.org)
======
fork from https://github.com/caixw/gobuild

gobuild 是一个简单的 Go 代码热编译工具。
会实时监控指定目录下的文件变化(重命名，删除，创建，添加)，并编译和运行程序。

本项目使用 Go Modules 管理依赖，无需将代码放在 GOPATH/src 下。


#### 命令行语法:
```shell
gobuild [options] [dependents]

options:
 -h    显示当前帮助信息；
 -v    显示 gobuild 和 Go 程序的版本信息；
 -r    是否搜索子目录，默认为 true；
 -i    是否显示被标记为 IGNORE 的日志内容，默认为 false，即不显示；
 -o    执行编译后的可执行文件名；
 -x    传递给编译程序的参数；
 -ext  需要监视的扩展名，默认值为"go"，区分大小写，会去掉每个扩展名的首尾空格。
       若需要监视所有类型文件，请使用 *，传递空值代表不监视任何文件；
 -main 指定需要编译的文件，默认为""。

dependents:
 指定其它依赖的目录，只能出现在命令的尾部。
```


#### 常见用法:
```shell
 // 监视当前目录下的文件，若发生变化，则触发 go build -main="*.go"
 gobuild

 // 监视当前目录和 /path/to/other-project 目录下的文件，
 // 若发生变化，则触发 go build -main="main.go"
 gobuild -main=main.go /path/to/other-project

 // 显示版本信息，等同于 gobuild -v
 gobuild version
```

由 `gobuild` 启动的子进程会自动跳过监视模式，避免构建自身时产生自监视循环。

`node_modules` 目录始终不会被监视；`vendor` 和 `test` 目录可通过 `-vendor`、`-test` 参数控制。


#### 支持平台:

平台支持依赖 [colors](https://github.com/issue9/term) 与 [fsnotify](https://github.com/fsnotify/fsnotify) 两个包，
目前支持以下平台：Windows, Linux, OSX, BSD。


### 安装

```shell
go install github.com/penggy/gobuild@latest
```

也可以在克隆仓库后本地安装：

```shell
git clone https://github.com/penggy/gobuild.git
cd gobuild
go install .
```


### 版权

本项目采用 [MIT](https://opensource.org/licenses/MIT) 开源授权许可证，完整的授权说明可在 [LICENSE](LICENSE) 文件中找到。
