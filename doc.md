| 概念       | 关键字/示例                                                | 白话解释             |

| error 接口 | `type error interface{ Error() string }`                | 错误就是字符串          |
| 自定义错误    | `errors.New("xxx")` / `fmt.Errorf("xxx: %w", err)`      | 带上下文             |
| panic    | `panic("boom")`                                         | 立即停止当前 goroutine |
| recover  | `defer func(){ if e := recover(); e != nil { ... } }()` | 捕获 panic，避免崩溃    |
| 日志封装     | `log.New(io.MultiWriter(os.Stdout, logFile), ...)`      | 同时写控制台+文件        |
| 结构体标签    | `json:"name"`                                           | 指导 JSON 解析       |
