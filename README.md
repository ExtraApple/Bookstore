    bookstore
    ├── api/           # 接口层，处理请求
    ├── config/        # 配置文件结构体
    ├── global/        # 全局变量
    ├── initialize/    # 初始化模块（路由、DB、Redis）
    ├── middleware/    # 中间件（JWT）
    ├── model/         # 数据模型（对应数据库表）
    ├── service/       # 业务逻辑层
    ├── utils/         # 工具函数
    ├── config.yaml    # 配置文件（数据库/Redis等信息）
    ├── go.mod         # Go 模块依赖
    ├── main.go        # 项目入口
    └── README.md

实现了图书的CURD以及用户登录