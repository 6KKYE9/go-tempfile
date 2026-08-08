# go-tempfile

别为了看个文件大小、生成个 uuid 去下 App，一条命令的事。

创建带随机后缀的临时文件，零依赖。

## 用法

```bash
go run . -p myapp -c "hello"   # 建一个带内容的临时文件，打印路径后删除
go run . -d ./tmp -k           # 指定目录并保留
```

默认写到系统临时目录，用完自动删（除非加 `-k`）。底层用 `os.CreateTemp`，并发安全。
