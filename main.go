package main

import (
	"fmt"
	"os"
)

// 在指定目录建一个带前缀的临时文件，写入可选内容，返回路径。
// 用 os.CreateTemp，自带随机后缀，多进程同时跑也不会撞名。
func makeTemp(dir, prefix, content string) (string, error) {
	if dir == "" {
		dir = os.TempDir()
	}
	f, err := os.CreateTemp(dir, prefix+"-*")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if content != "" {
		if _, err := f.WriteString(content); err != nil {
			return "", err
		}
	}
	return f.Name(), nil
}

func main() {
	dir := ""
	prefix := "tmp"
	content := ""
	keep := false

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-d", "--dir":
			if i+1 < len(args) {
				dir = args[i+1]
				i++
			}
		case "-p", "--prefix":
			if i+1 < len(args) {
				prefix = args[i+1]
				i++
			}
		case "-c", "--content":
			if i+1 < len(args) {
				content = args[i+1]
				i++
			}
		case "-k", "--keep":
			keep = true
		case "-h", "--help":
			fmt.Println("go-tempfile 创建临时文件")
			fmt.Println("用法: go-tempfile [-d 目录] [-p 前缀] [-c 内容] [-k]")
			fmt.Println("  -k  保留文件（默认用完就删）")
			return
		}
	}

	path, err := makeTemp(dir, prefix, content)
	if err != nil {
		fmt.Fprintln(os.Stderr, "创建失败:", err)
		os.Exit(1)
	}

	if !keep {
		defer os.Remove(path)
	}

	fmt.Println(path)
}
