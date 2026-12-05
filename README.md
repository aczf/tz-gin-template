# gin-example

gin应用示例

## 热重载

使用 [`github.com/air-verse/air`](https://github.com/air-verse/air) 进行热重载，配置文件为 [`.air.toml`](.air.toml)。首次使用需先全局安装：

```
go install github.com/air-verse/air@latest
```

## 快速预览

```
air
```

## 目录结构

```
├─common      //各层级都会复用的结构体及函数，比如错误处理
├─config        //配置文件
├─controller    //所有与HTTP请求相关的业务逻辑都放在controller层中
├─logger        //日志
├─middleware    //中间件
├─model         //模型
├─pkg         //额外的功能的实现的包
├─router        //路由
├─service       //服务
│  └─validator  //自定义数据校验
└─sql
```

## 示例代码

tz-gin提供了部分简单的示例代码，其放在 `*-example.go`下，作为快速上手的示例

## 数据库

数据库sql文件为 `gin-example.sql` ，请设置环境变量以指定数据库，该sql文件只存储基本表结构而不应存在数据，数据库的更新则应以增量更新的方式 `gin-example-unix_timestamp.up.sql`

使用 `APP_MYSQL_DSN` 时，未指定 `parseTime` 会自动开启，显式设置会保留。

## 环境变量

环境变量名及其默认值在 `config/config.go` 中定义。**在开发过程中**，也可以通过 `.env` 文件配置相关参数（进程已有环境变量优先级高于 `.env`），项目开发时应拷贝 `.env.example` 为 `.env`。其余可选配置（`APP_ADDR`、`APP_ALLOW_CREDENTIALS`、`APP_TRUSTED_PROXIES`、`HTTP_MAX_BODY_BYTES`、`HTTP_*_TIMEOUT`、`APP_MYSQL_*` 连接池等）见 `.env.example`。

- 项目**实际**上线时， `APP_PROD` 应设置为 `true`（布尔解析），以开启生产模式
- 项目**实际**上线时，若启用 Session， `APP_SECRET` 应设置为不少于 32 字节的非默认强随机字符串并保密
- 项目**实际**上线时， `APP_ALLOW_HEADERS` `APP_ALLOW_ORIGINS` 应设置来防止存在的跨域 `CORS` 风险，如果有多个则使用 `|` 分开

## 日志

日志基于标准库 `log/slog`，共有 4 种级别：`debug`、`info`、`warn`、`error`，可在 `APP_LOG_LEVEL` 中配置，默认 `info`。

开发模式向标准输出打印文本格式日志；生产模式输出 JSON 格式日志。配置 `APP_LOG_FILE` 后由 `lumberjack` 按大小轮转文件。访问日志同步记录请求方法、路由、状态码、耗时、客户端 IP 与 `request_id`，不记录请求体、查询串、Cookie 或 Authorization。

**记录日志**：
项目开发过程中，建议使用 `logger.Infof` / `logger.Warnf` / `logger.Errorf` / `logger.Debugf` 或 `logger.FromContext(ctx)` 输出，而不是使用 `fmt.Print`，具体用法可见 `logger/logger.go`。

# 项目开发规范

#### tz-gin受到 koa 洋葱模型的思想，故设计如下的项目开发规范

## session

使用 `middleware/session.go` 下提供的函数进行 session 的处理（写操作返回 `error`，自定义结构体需在启动时通过 `middleware.RegisterSessionTypes` 注册），session 的密钥应在**生产环境**中通过**环境变量**形式传入 `APP_SECRET`

## model

- `model` 中定义了与数据库相对应的模型，请在结构体的各字段中详细的写出相关的 `tag`
- 在 `model.go` 中提供了 `baseModel` ，在声明模型是应该包含该结构体
- 在 `scopes.go` 中提供了一些基础常见的服用逻辑，同时，在项目中，你也应该将一些复用通用的逻辑写在此处

## controller 的注册方式

将对相同资源处理的方法绑定在同一个结构体上，详情可见示例 `controller/hello-example.go`

同时将该结构体注册到 `controller/controller.go`的 `Controller`结构体中

## service 的注册方式

注册方式同controller相同，将对相同资源处理的方法绑定在同一个结构体上，示例见 `service/hello-example.go`

同时将该结构体注册到 `service/service.go`的 `Service`结构体中

## controller & service

- 在 `router/router.go` 中通过 `service.New(db)` 与 `controller.New(srv)` 显式注入依赖
- 在 `controller` 中绑定请求参数，将 `c.Request.Context()` 与所需参数传入 `service`
- `service` 返回业务数据与错误，`controller` 成功时通过 `controller.ResponseNew(c, resp)` 输出响应，失败时通过 `c.Error(err)` 交由错误处理中间件

## 错误异常处理

在出现非法操作或调用出错时，可使用 `common` 包下的 `AppError` 构造方法（`BadRequest`、`Unauthorized`、`Forbidden`、`NotFound`、`Conflict`、`Internal`）并通过 `c.Error(err)` 交给中间件处理。客户端统一收到 `{code, message, data, requestId}` 格式 JSON 与对应 HTTP 状态码（400/401/403/404/413/500），内部根因仅记录在服务端日志中。

使用 `ShouldBindJSON` 时，可用 `c.Error(err).SetType(gin.ErrorTypeBind)` 标记绑定错误。空或不完整的 JSON 会返回 `400`。

```go
const (
 CodeOK              = 0
 CodeInvalidParam    = 40000 // 400
 CodeUnauthorized    = 40100 // 401
 CodeForbidden       = 40300 // 403
 CodeNotFound        = 40400 // 404
 CodeConflict        = 40900 // 409
 CodePayloadTooLarge = 41300 // 413
 CodeInternal        = 50000 // 500
)
```

当你想自定义错误码时，请与前端进行沟通

## 自定义校验规则书写方式

- 校验规则应书写两个函数，一个函数为校验规则判断函数，另一个函数为翻译函数，俩函数原型如下

  ```go
  func(fl FieldLevel) bool  // 校验函数
  func(ut ut.Translator) error // 翻译函数

  ```

  以下是我们提供的示例代码，也可在 `service/validator/validators.go` 和 `service/validator/translations.go` 看到

  ```go
  // 校验函数
  func timing(fl validator.FieldLevel) bool {   // 自定义应满足的时间
   if date, ok := fl.Field().Interface().(time.Time); ok {
    today := time.Now()
    if today.After(date) {
     return false
    }
   }
   return true
  }


  // 翻译函数
  func timingTransZh(ut ut.Translator) error {
   return ut.Add("timing", "{0}输入的时间不符合要求", true) // {0}表示会替代加了该校验的字段
  }
  ```

- 自定义校验的注册应放在 `service/validator/validator.go` 的 `validatorHandleRouter` 中，`key` 值表示的是自定义校验的名称
- 校验规则应写在 `validators.go` 下面，翻译1则应写在 `translations.go` 下面

## 关于对函数式编程的支持

详细内容见 [pkg和函数式文档](pkg/README.md)
