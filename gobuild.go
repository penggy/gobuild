// Copyright 2015 by caixw, All rights reserved.
// Use of this source code is governed by a MIT
// license that can be found in the LICENSE file.

// 一个简单的 Go 语言热编译工具。
//
// 监视指定目录(可同时监视多个目录)下文件的变化，触发`go build`指令，
// 实时编译指定的 Go 代码，并在编译成功时运行该程序。
// 具体命令格式可使用`gobuild -h`来查看。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/issue9/term/colors"
	"github.com/penggy/go-cache"
)

// 当前程序的主要版本号
const mainVersion = "0.6.4"

// 由 gobuild 启动的子进程标记，用于避免自监视循环。
const gobuildChildEnv = "GOBUILD_CHILD"

// 与版号相关的变量
var (
	buildDate  string // 由链接器提供此值。
	commitHash string // 由链接器提供此值。
	version    string
)

func init() {
	version = mainVersion
	if len(buildDate) > 0 {
		version += ("+" + buildDate)
	}
}

func main() {
	var showHelp, showVersion, recursive, vendor, test, showIgnoreLog bool
	var mainFiles, outputName, extString, appArgs, tags, ldflags string
	var delaySeconds, coolingSeconds uint

	flag.BoolVar(&showHelp, "h", false, "显示帮助信息；")
	flag.BoolVar(&showVersion, "v", false, "显示版本号；")
	flag.BoolVar(&recursive, "r", true, "是否查找子目录；")
	flag.BoolVar(&vendor, "vendor", false, "是否监视 vendor 子目录；")
	flag.BoolVar(&test, "test", false, "是否监视 test 子目录；")
	flag.BoolVar(&showIgnoreLog, "i", false, "是否显示被标记为 IGNORE 的日志内容；")
	flag.StringVar(&outputName, "o", "", "指定输出名称，程序的工作目录随之改变；")
	flag.StringVar(&appArgs, "x", "", "传递给编译程序的参数；")
	flag.StringVar(&extString, "ext", "go", "指定监视的文件扩展，区分大小写。* 表示监视所有类型文件，空值代表不监视任何文件；")
	flag.StringVar(&mainFiles, "main", "", "指定需要编译的文件；")
	flag.UintVar(&delaySeconds, "delay", 2, "延时编译时间（秒）")
	flag.UintVar(&coolingSeconds, "cooling", 5, "编译冷却期时间（秒），冷却期内不监视文件变动")
	flag.StringVar(&tags, "tags", "", "go build tags")
	flag.StringVar(&ldflags, "ldflags", "", "go build ldflags")
	flag.Usage = usage
	flag.Parse()

	if isChildProcess() {
		warn.Println("检测到 GOBUILD_CHILD 标记，跳过监视以避免自监视循环")
		return
	}

	if len(flag.Args()) == 1 && flag.Args()[0] == "version" {
		showVersion = true
	}

	switch {
	case showHelp:
		flag.Usage()
		return
	case showVersion:
		fmt.Fprintln(os.Stdout, "gobuild", version, "build with", runtime.Version(), runtime.GOOS+"/"+runtime.GOARCH)

		if len(commitHash) > 0 {
			fmt.Fprintln(os.Stdout, "commitHash:", commitHash)
		}
		return
	case showIgnoreLog:
		ignore = log.New(&logWriter{out: os.Stderr, color: colors.Default, prefix: "[IGNO]"}, "", log.Ltime)
	}

	wd, err := os.Getwd()
	if err != nil {
		erro.Println("获取当前工作目录时，发生以下错误:", err)
		return
	}

	if err := validateWatchPaths(flag.Args()); err != nil {
		erro.Println(err)
		return
	}

	// 初始化 goCmd 的参数
	args := []string{"build", "-o", outputName}
	if len(tags) > 0 {
		args = append(args, "-tags", tags)
	}
	if len(ldflags) > 0 {
		args = append(args, "-ldflags", ldflags)
	}
	if len(mainFiles) > 0 {
		args = append(args, mainFiles)
	}

	for {
		b := &builder{
			exts:           getExts(extString),
			appName:        getAppName(outputName, wd),
			appArgs:        splitArgs(appArgs),
			goCmdArgs:      args,
			delaySeconds:   delaySeconds,
			coolingSeconds: coolingSeconds,
		}
		if b.delaySeconds > 0 {
			b.cache = cache.New(time.Duration(delaySeconds)*time.Second, time.Second)
			b.cache.OnEvicted(func(k string, v interface{}) {
				go b.build()
			})
		}
		if err := b.initWatcher(recursivePaths(recursive, vendor, test, append(flag.Args(), wd))); err != nil {
			erro.Println(err)
			return
		}
		b.triggerBuild()
		b.wg.Add(1)
		go b.watch()
		b.wg.Wait()
	}
}

func splitArgs(args string) []string {
	ret := make([]string, 0, 10)
	var state byte
	var start, index int

	for index = 0; index < len(args); index++ {
		b := args[index]
		if b == ' ' {
			if state != ' ' {
				ret = append(ret, args[start:index])
				state = ' '
			}
			start = index + 1
			continue
		}

		if b == '=' {
			if state != '=' {
				ret = append(ret, args[start:index])
				state = '='
			}
			start = index + 1
			continue
		}

		state = 0
	} // end for

	if start < len(args) {
		ret = append(ret, args[start:])
	}

	info.Println("给程序传递了以下参数：", ret)

	return ret
}

func usage() {
	fmt.Fprintln(os.Stdout, `gobuild 是 Go 的热编译工具，监视文件变化，并编译和运行程序。

命令行语法：
 gobuild [options] [dependents]

 options:`)

	flag.CommandLine.SetOutput(os.Stdout)
	flag.PrintDefaults()

	fmt.Fprintln(os.Stdout, `
 dependents:
  指定其它依赖的目录，只能出现在命令的尾部。


常见用法:

 gobuild
   监视当前目录，若有变动，则重新编译当前目录下的 *.go 文件；

 gobuild -main=main.go
   监视当前目录，若有变动，则重新编译当前目录下的 main.go 文件；

 gobuild -v
 gobuild version
   显示版本信息；

 gobuild -main="main.go" dir1 dir2
   监视当前目录及 dir1 和 dir2，若有变动，则重新编译当前目录下的 main.go 文件；


NOTE: 不会监视隐藏文件、隐藏目录和 node_modules 目录下的文件；由 gobuild 启动的子进程不会再次进入监视模式，以避免自监视循环。

源代码采用 MIT 开源许可证，并发布于 https://github.com/penggy/gobuild`)
}

// 当前进程是否为 gobuild 启动的子进程。
func isChildProcess() bool {
	return os.Getenv(gobuildChildEnv) == "1"
}

// 构造启动子进程时使用的环境变量，带上 gobuild 子进程标记。
func childEnv() []string {
	return append(os.Environ(), gobuildChildEnv+"=1")
}

// 校验命令行指定的监视目录是否存在。
func validateWatchPaths(paths []string) error {
	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("监视目录 %s 无效: %w", path, err)
		}
	}
	return nil
}

// 根据 recursive 值确定是否递归查找 paths 每个目录下的子目录。
func recursivePaths(recursive, vendor, test bool, paths []string) []string {
	if !recursive {
		return paths
	}

	ret := []string{}

	walk := func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			erro.Println("在遍历监视目录时，发生以下错误:", err)
			return nil
		}
		if fi == nil {
			return nil
		}

		if fi.IsDir() && fi.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if fi.IsDir() && !vendor && fi.Name() == "vendor" {
			return filepath.SkipDir
		}
		if fi.IsDir() && !test && fi.Name() == "test" {
			return filepath.SkipDir
		}
		if fi.IsDir() && strings.Index(path, "/.") < 0 {
			ret = append(ret, path)
		}
		return nil
	}

	for _, path := range paths {
		if err := filepath.Walk(path, walk); err != nil {
			erro.Println("在遍历监视目录时，发生以下错误:", err)
		}
	}

	return ret
}

// 将 extString 分解成数组，并清理掉无用的内容，比如空字符串
func getExts(extString string) []string {
	exts := strings.Split(extString, ",")
	ret := make([]string, 0, len(exts))

	for _, ext := range exts {
		ext = strings.TrimSpace(ext)

		if len(ext) == 0 {
			continue
		}
		if ext[0] != '.' {
			ext = "." + ext
		}
		ret = append(ret, ext)
	}

	switch {
	case len(ret) == 0: // 允许不监视任意文件，但输出一信息来警告
		warn.Println("将 ext 设置为空值，意味着不监视任何文件的改变！")
	case len(ret) > 0:
		info.Println("系统将监视以下类型的文件:", ret)
	}

	return ret
}

func getAppName(outputName, wd string) string {
	if len(outputName) == 0 {
		outputName = filepath.Base(wd)
	}
	if runtime.GOOS == "windows" && !strings.HasSuffix(outputName, ".exe") {
		outputName += ".exe"
	}
	if strings.IndexByte(outputName, '/') < 0 || strings.IndexByte(outputName, filepath.Separator) < 0 {
		outputName = wd + string(filepath.Separator) + outputName
	}

	// 转成绝对路径
	outputName, err := filepath.Abs(outputName)
	if err != nil {
		erro.Println(err)
	}

	info.Println("输出文件为:", outputName)

	return outputName
}
