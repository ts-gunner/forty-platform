


```text

backend-enhance/
├── cmd/server/main.go              # 只组装 + 启动，10 行以内
├── internal/                       # go特性： internal 包只能被其父目录树内的代码 import 项目外部的代码 import 它会直接编译报错
│   ├── app.go                      # App 容器：Config/Logger/DB/Redis/Enforcer/IdGen/Store
│   ├── router.go                   # 整个依赖图，一个文件从上往下读
│   ├── bootstrap/                  # config/logger/mysql/redis/casbin/sonyflake/storage 初始化
│   ├── middleware/                 # auth(用Enforcer)/log/cors，构造注入
│   ├── pkg/                        # 纯工具：crypt/excelutil/idgen/wechat
│   └── module/
│       ├── system/                 # 先搬这个，被所有人依赖
│       │   ├── module.go           # New() 内部组装 + RegisterRoutes()
│       │   ├── handler/  service/  model/   # model 内含 entity/request/response
│       │   └── task.go             # 旧 system/task 搬进来
│       ├── crm/
│       ├── audit/
│       └── analysis/
├── config/config.yaml
├── tests/
└── Makefile

```