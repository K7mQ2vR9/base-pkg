# base-pkg 公共接口开发清单

2026-12-05用户确认公共手机号格式工具，并指定将base-pkg最低Go版本及toolchain升级到1.27.0。新增P333 commonTool.NormalizePhoneNumber，依赖phonenumbers/v2 v2.0.16，x/text统一v0.41.0、protobuf统一v1.36.12；公共入口333。直接依赖公共包且原声明较低的auth-rpc/user-rpc/common-rpc已同步Go1.27，API既有1.27声明保持；未修改业务协议、发布tag或运行测试/构建。

[公共函数完整定义](README.md#phone-normalization)。

2026-12-05用户已逐项确认commonTool.NormalizePhoneNumber(phoneCode, phone string) (string, error)的定义。实施前核对到所选phonenumbers/v2 v2.0.16及x/text v0.41.0要求Go1.25，公共包当前Go1.22；提高go/toolchain基线的兼容性影响正在补充确认。尚未新增源码或已开发编号，公共入口仍332，未测试/构建/发布。见[已确认函数及版本影响](../common-rpc/docs/SMS_DATA_DESIGN.md#phone-tool-contract)。

2026-12-05因单条短信开发拟新增commonTool.NormalizePhoneNumber(phoneCode, phone string) (string, error)，完整[扣减入/返回/边界合同](../common-rpc/docs/SMS_DATA_DESIGN.md#phone-tool-contract)已集中提交用户确认，尚未修改公共源码或分配已开发编号；公共入口仍332，未测试/构建/发布。

2026-12-05按用户确认新增公共P332 commonTool.ValidateTOTPCode(code string) error：恰好6位ASCII数字，前导零保留，不裁剪/补零/转换；合法nil、非法既有ErrInvalidTOTPCode（errors.Is识别），不回显扣减入。公共VerifyTOTPAt内部复用，当前已开发的用户/管理员API与RPC统一调用。只收口格式规则，实际TOTP匹配、当前/上一30秒窗口、防重放、预算、版本及事务职责保持。公共导出入口332，HTTP/RPC/SDK方法数量及字段不变；未测试、构建、运行范例、联调、数据库操作/迁移或发布。 [完整入参、返回及使用说明](commonTool/TOTP.md#公共验证码格式校验p3322026-12-05源码完成)。

2026-12-05清单组织统一：本项目所有接口集中在本文件，逐项“详细设计”关联业务文档；缺少完整设计的标记待补充/待复盘。组件说明或管理员设计中注明待核对的，不表示已补齐全部接口细节。SDK/前端只登记消费关系，不冒充服务端；本次清单整理不改变接口协议、注册、运行验证或部署状态。

2026-12-04按新设计完成本人安全详情：POST /userSecurity/getDetail严格{}，普通认证后用本人UID调用R046一次，API固定十一字段、RPC新白名单十五字段。独立密保邮箱/电话原值展示，秘密/哈希不返回；只读事务全量核对配置及临时绑定原版本。新增P331 ValidateTOTPSecret纯格式工具，H015共用CurrentUser且协议保持。RPC/API make code及本地SDK导出完成；API12/稳定33/遗留21、RPC71/SDK97/公共331；未测试、构建、联调、数据库操作/迁移或发布。 见[接口设计](../user-rpc/docs/frontend-user/security.md)。

历史设计记录（现已按新设计完成，以下数量为提案时状态）：2026-12-04公共函数提案：拟新增commonTool.ValidateTOTPSecret(secret string) error，纯规范Base32格式校验，复用既有私有decodeTOTPSecret；合法nil、非法既有ErrInvalidTOTPSecret，不运行验证码匹配/生成或返回秘密。入参/返回及使用范围见[F07完整设计](../user-rpc/docs/frontend-user/security.md#公共工具新增契约)。尚待用户确认，未新增源码/实际接口编号，当前公共入口330及发布版本保持。

2026-12-04新增P330 ValidateEmail(value string) error，导出函数/方法330项；纯格式校验，合法nil、非法ErrInvalidEmail可errors.Is识别。保留扣减入大小写，R006/R003已接入；无测试、构建、联调、数据库操作或发布，v0.1.0保持。见[邮箱工具](README.md#邮箱格式校验)。

2026-12-04新增P329 ValidatePasswordHash，导出函数/方法329项；仅校验固定PHC格式，与VerifyPassword共用解析，不执行Argon2id。新R002/R068已接入，未测试、构建、运行范例、生成、联调或发布；无数据库操作，v0.1.0保持。详见[使用说明](commonTool/PASSWORD_HASH.md#仅校验存储哈希格式)。

更新日期：2026-11-30。按当前工作区源码初始化；本轮未执行测试、构建、服务联调或发布。源码/协议/生成注册存在不等于运行验证通过，外部调用关系尚未确认。后续每次接口开发、替换或删除同步维护本清单，稳定编号保留，不改写历史记录。

## 公共调用入口

本包不注册HTTP/RPC业务路由。以下覆盖非测试、非生成Go源码的导出函数/方法声明，按组件路径区分同名入口；构建标签适用性、签名及配置类型以链接源码和[组件总指南](README.md)为准。配置字段、常量及类型变更继续在对应组件说明登记，不把声明数量当作运行可用性。

| 编号 | 导出入口 | 源码 | 开发/验证状态 | 替代及清理状态 | 详细设计 |
|---|---|---|---|---|---|
| P001 | `aesGCM/New` | [aesGCM/config.go:22](./aesGCM/config.go#L22) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P002 | `aesGCM/Cipher.Encrypt` | [aesGCM/config.go:34](./aesGCM/config.go#L34) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P003 | `aesGCM/Cipher.Decrypt` | [aesGCM/config.go:39](./aesGCM/config.go#L39) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P004 | `aesGCM/Configure` | [aesGCM/config.go:47](./aesGCM/config.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P005 | `aesGCM/ConfiguredCipher` | [aesGCM/config.go:57](./aesGCM/config.go#L57) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P006 | `aesGCM/Encrypt` | [aesGCM/crypt.go:14](./aesGCM/crypt.go#L14) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P007 | `aesGCM/Decrypt` | [aesGCM/crypt.go:23](./aesGCM/crypt.go#L23) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P008 | `amqp/kafka/v2/NewConsumer` | [amqp/kafka/v2/consume.go:47](./amqp/kafka/v2/consume.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P009 | `amqp/kafka/v2/Consumer.ConsumeMessagesWithContext` | [amqp/kafka/v2/consume.go:87](./amqp/kafka/v2/consume.go#L87) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P010 | `amqp/kafka/v2/Consumer.ConsumeBatchesWithContext` | [amqp/kafka/v2/consume.go:94](./amqp/kafka/v2/consume.go#L94) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P011 | `amqp/kafka/v2/Consumer.Close` | [amqp/kafka/v2/consume.go:183](./amqp/kafka/v2/consume.go#L183) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P012 | `amqp/kafka/v2/WithMaxRetry` | [amqp/kafka/v2/option.go:10](./amqp/kafka/v2/option.go#L10) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P013 | `amqp/kafka/v2/WithWorkerBuffer` | [amqp/kafka/v2/option.go:18](./amqp/kafka/v2/option.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P014 | `amqp/kafka/v2/WithBatchSize` | [amqp/kafka/v2/option.go:26](./amqp/kafka/v2/option.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P015 | `amqp/kafka/v2/WithFlushInterval` | [amqp/kafka/v2/option.go:34](./amqp/kafka/v2/option.go#L34) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P016 | `amqp/kafka/v2/WithShutdownTimeout` | [amqp/kafka/v2/option.go:43](./amqp/kafka/v2/option.go#L43) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P017 | `amqp/kafka/v2/WithDLQTopic` | [amqp/kafka/v2/option.go:52](./amqp/kafka/v2/option.go#L52) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P018 | `amqp/kafka/v2/WithDLQHandler` | [amqp/kafka/v2/option.go:59](./amqp/kafka/v2/option.go#L59) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P019 | `amqp/rabbitMq/operationError.Error` | [amqp/rabbitMq/config.go:171](./amqp/rabbitMq/config.go#L171) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P020 | `amqp/rabbitMq/operationError.Unwrap` | [amqp/rabbitMq/config.go:172](./amqp/rabbitMq/config.go#L172) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P021 | `amqp/rabbitMq/NewRabbitMQ` | [amqp/rabbitMq/conn.go:79](./amqp/rabbitMq/conn.go#L79) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P022 | `amqp/rabbitMq/RabbitMQ.Close` | [amqp/rabbitMq/conn.go:259](./amqp/rabbitMq/conn.go#L259) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P023 | `amqp/rabbitMq/RabbitMQ.Consume` | [amqp/rabbitMq/consume.go:32](./amqp/rabbitMq/consume.go#L32) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P024 | `amqp/rabbitMq/Permanent` | [amqp/rabbitMq/errors.go:10](./amqp/rabbitMq/errors.go#L10) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P025 | `amqp/rabbitMq/Retryable` | [amqp/rabbitMq/errors.go:19](./amqp/rabbitMq/errors.go#L19) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P026 | `amqp/rabbitMq/processingError.Error` | [amqp/rabbitMq/errors.go:31](./amqp/rabbitMq/errors.go#L31) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P027 | `amqp/rabbitMq/processingError.Unwrap` | [amqp/rabbitMq/errors.go:32](./amqp/rabbitMq/errors.go#L32) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P028 | `amqp/rabbitMq/Message.DecodeJSON` | [amqp/rabbitMq/message.go:59](./amqp/rabbitMq/message.go#L59) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P029 | `amqp/rabbitMq/WithMessageID` | [amqp/rabbitMq/message.go:71](./amqp/rabbitMq/message.go#L71) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P030 | `amqp/rabbitMq/WithHeaders` | [amqp/rabbitMq/message.go:74](./amqp/rabbitMq/message.go#L74) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P031 | `amqp/rabbitMq/WithCorrelationID` | [amqp/rabbitMq/message.go:79](./amqp/rabbitMq/message.go#L79) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P032 | `amqp/rabbitMq/NewJSONMessage` | [amqp/rabbitMq/message.go:85](./amqp/rabbitMq/message.go#L85) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P033 | `amqp/rabbitMq/RabbitMQ.Publish` | [amqp/rabbitMq/provider.go:16](./amqp/rabbitMq/provider.go#L16) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P034 | `amqp/rabbitMq/RabbitMQ.PublishJSON` | [amqp/rabbitMq/provider.go:53](./amqp/rabbitMq/provider.go#L53) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P035 | `amqp/rabbitMq/RabbitMQ.PublishBatch` | [amqp/rabbitMq/provider.go:69](./amqp/rabbitMq/provider.go#L69) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P036 | `amqp/rabbitMq/amqpConnection.Channel` | [amqp/rabbitMq/transport.go:37](./amqp/rabbitMq/transport.go#L37) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P037 | `amqp/rabbitMq/deadlineConn.Write` | [amqp/rabbitMq/transport.go:47](./amqp/rabbitMq/transport.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](amqp/rabbitMq/README.md)（接口细节待逐项核对） |
| P038 | `app/InitAppServer` | [app/appServer.go:28](./app/appServer.go#L28) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P039 | `app/WithWhiteHeaderPathSMOption` | [app/start.go:16](./app/start.go#L16) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P040 | `app/WithDebugOption` | [app/start.go:22](./app/start.go#L22) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P041 | `app/WithAESGCM` | [app/start.go:29](./app/start.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P042 | `app/WithMaxConcurrency` | [app/start.go:39](./app/start.go#L39) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P043 | `app/WithRequestBody` | [app/start.go:50](./app/start.go#L50) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P044 | `app/WithCheckTokenHandleSMOption` | [app/start.go:60](./app/start.go#L60) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P045 | `app/WithCheckTokenHandleWithErrSMOption` | [app/start.go:68](./app/start.go#L68) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P046 | `app/WithCheckTokenHandleWithUserInfoSMOption` | [app/start.go:73](./app/start.go#L73) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P047 | `app/WithTrustedProxyCIDRs` | [app/start.go:85](./app/start.go#L85) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P048 | `app/NewServerMiddleware` | [app/start.go:120](./app/start.go#L120) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P049 | `app/ServerMiddleware.ApiUseMiddleware` | [app/start.go:142](./app/start.go#L142) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P050 | `app/NewServerWithCORS` | [app/traceServer.go:35](./app/traceServer.go#L35) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P051 | `app/requestTraceRouter.ServeHTTP` | [app/traceServer.go:121](./app/traceServer.go#L121) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](app/CORS.md)（接口细节待逐项核对） |
| P052 | `appMiddleware/WithCheckOption` | [appMiddleware/apiAuthMiddleware.go:13](./appMiddleware/apiAuthMiddleware.go#L13) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P053 | `appMiddleware/NewUserAgentMiddleware` | [appMiddleware/apiAuthMiddleware.go:26](./appMiddleware/apiAuthMiddleware.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P054 | `appMiddleware/UserAgentMiddleware.Handle` | [appMiddleware/apiAuthMiddleware.go:42](./appMiddleware/apiAuthMiddleware.go#L42) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P055 | `appMiddleware/WithCheckOptionWithErr` | [appMiddleware/apiAuthMiddlewareWithErr.go:13](./appMiddleware/apiAuthMiddlewareWithErr.go#L13) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P056 | `appMiddleware/WithCheckOptionWithUserInfo` | [appMiddleware/apiAuthMiddlewareWithErr.go:18](./appMiddleware/apiAuthMiddlewareWithErr.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P057 | `appMiddleware/NewUserAuthMiddlewareWithErr` | [appMiddleware/apiAuthMiddlewareWithErr.go:31](./appMiddleware/apiAuthMiddlewareWithErr.go#L31) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P058 | `appMiddleware/UserAuthMiddlewareWithErr.Handle` | [appMiddleware/apiAuthMiddlewareWithErr.go:47](./appMiddleware/apiAuthMiddlewareWithErr.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P059 | `appMiddleware/MustAuthTokenRequest` | [appMiddleware/apiAuthToken.go:43](./appMiddleware/apiAuthToken.go#L43) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P060 | `appMiddleware/MustAuthTokenRequestWithErr` | [appMiddleware/apiAuthToken.go:55](./appMiddleware/apiAuthToken.go#L55) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P061 | `appMiddleware/CloseVerifyOption` | [appMiddleware/apiHeader.go:16](./appMiddleware/apiHeader.go#L16) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P062 | `appMiddleware/WithDebugOption` | [appMiddleware/apiHeader.go:22](./appMiddleware/apiHeader.go#L22) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P063 | `appMiddleware/WithTrustedProxyCIDRs` | [appMiddleware/apiHeader.go:29](./appMiddleware/apiHeader.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P064 | `appMiddleware/NewApiHeaderMiddleware` | [appMiddleware/apiHeader.go:47](./appMiddleware/apiHeader.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P065 | `appMiddleware/ApiHeaderMiddleware.SetNoVerify` | [appMiddleware/apiHeader.go:57](./appMiddleware/apiHeader.go#L57) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P066 | `appMiddleware/ApiHeaderMiddleware.Handle` | [appMiddleware/apiHeader.go:65](./appMiddleware/apiHeader.go#L65) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P067 | `appMiddleware/NewApiRequestDecryptMiddleware` | [appMiddleware/apiRequestDecrypt.go:30](./appMiddleware/apiRequestDecrypt.go#L30) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P068 | `appMiddleware/ApiRequestDecryptMiddleware.Handle` | [appMiddleware/apiRequestDecrypt.go:49](./appMiddleware/apiRequestDecrypt.go#L49) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P069 | `appMiddleware/ApiRequestDecryptMiddleware.RequestDecrypt` | [appMiddleware/apiRequestDecrypt.go:67](./appMiddleware/apiRequestDecrypt.go#L67) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P070 | `appMiddleware/WithCheckServiceStatusCheckOption` | [appMiddleware/checkServiceStatusMiddleware.go:18](./appMiddleware/checkServiceStatusMiddleware.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P071 | `appMiddleware/NewCheckServiceStatusMiddleware` | [appMiddleware/checkServiceStatusMiddleware.go:32](./appMiddleware/checkServiceStatusMiddleware.go#L32) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P072 | `appMiddleware/CheckServiceStatusMiddleware.Handle` | [appMiddleware/checkServiceStatusMiddleware.go:48](./appMiddleware/checkServiceStatusMiddleware.go#L48) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P073 | `appMiddleware/CheckServiceStatusRequest` | [appMiddleware/checkServiceStatusMiddleware.go:61](./appMiddleware/checkServiceStatusMiddleware.go#L61) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P074 | `appMiddleware/NewConcurrencyLimiter` | [appMiddleware/concurrencyLimiterMiddleware.go:17](./appMiddleware/concurrencyLimiterMiddleware.go#L17) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P075 | `appMiddleware/ConcurrencyLimiter.Handle` | [appMiddleware/concurrencyLimiterMiddleware.go:24](./appMiddleware/concurrencyLimiterMiddleware.go#L24) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P076 | `appMiddleware/NewCorsMiddlewareWithConfig` | [appMiddleware/corsConfig.go:31](./appMiddleware/corsConfig.go#L31) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P077 | `appMiddleware/CorsMiddleware.Bind` | [appMiddleware/corsConfig.go:60](./appMiddleware/corsConfig.go#L60) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P078 | `appMiddleware/NewCorsMiddleware` | [appMiddleware/corsMiddleware.go:17](./appMiddleware/corsMiddleware.go#L17) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P079 | `appMiddleware/CorsMiddleware.Handle` | [appMiddleware/corsMiddleware.go:22](./appMiddleware/corsMiddleware.go#L22) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P080 | `appMiddleware/CorsMiddleware.Handler` | [appMiddleware/corsMiddleware.go:37](./appMiddleware/corsMiddleware.go#L37) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P081 | `appMiddleware/NewRequestBodyMiddleware` | [appMiddleware/requestBodyMiddleware.go:31](./appMiddleware/requestBodyMiddleware.go#L31) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P082 | `appMiddleware/RequestBodyMiddleware.Handle` | [appMiddleware/requestBodyMiddleware.go:42](./appMiddleware/requestBodyMiddleware.go#L42) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P083 | `appMiddleware/WriteRequestBodyError` | [appMiddleware/requestBodyMiddleware.go:55](./appMiddleware/requestBodyMiddleware.go#L55) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P084 | `appMiddleware/requestBodyReadError.Error` | [appMiddleware/requestBodyMiddleware.go:71](./appMiddleware/requestBodyMiddleware.go#L71) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P085 | `appMiddleware/requestBodyReadError.Unwrap` | [appMiddleware/requestBodyMiddleware.go:72](./appMiddleware/requestBodyMiddleware.go#L72) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P086 | `appMiddleware/bufferedRequestBody.Close` | [appMiddleware/requestBodyMiddleware.go:80](./appMiddleware/requestBodyMiddleware.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P087 | `appMiddleware/NewRequestHeaderMiddleware` | [appMiddleware/requestHeaderMiddleware.go:18](./appMiddleware/requestHeaderMiddleware.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P088 | `appMiddleware/RequestHeaderMiddleware.Handle` | [appMiddleware/requestHeaderMiddleware.go:25](./appMiddleware/requestHeaderMiddleware.go#L25) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P089 | `appMiddleware/NewRpcAuthMiddleware` | [appMiddleware/rpcAuthMiddleware.go:26](./appMiddleware/rpcAuthMiddleware.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P090 | `appMiddleware/RpcAuthMiddleware.ServerOption` | [appMiddleware/rpcAuthMiddleware.go:35](./appMiddleware/rpcAuthMiddleware.go#L35) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P091 | `appMiddleware/EnsureRequestTrace` | [appMiddleware/traceHTTP.go:19](./appMiddleware/traceHTTP.go#L19) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](appMiddleware/AUTH.md)（接口细节待逐项核对） |
| P092 | `commonTool/HTTPStatusError.Error` | [commonTool/curl.go:33](./commonTool/curl.go#L33) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/REDIS_SHARDS.md)（接口细节待逐项核对） |
| P093 | `commonTool/NewHTTPClient` | [commonTool/curl.go:61](./commonTool/curl.go#L61) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/HTTP_CLIENT.md)（接口细节待逐项核对） |
| P094 | `commonTool/HTTPClient.Get` | [commonTool/curl.go:85](./commonTool/curl.go#L85) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P095 | `commonTool/HTTPClient.PostJSON` | [commonTool/curl.go:96](./commonTool/curl.go#L96) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/HTTP_CLIENT.md)（接口细节待逐项核对） |
| P096 | `commonTool/HTTPClient.Close` | [commonTool/curl.go:117](./commonTool/curl.go#L117) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/HTTP_CLIENT.md)（接口细节待逐项核对） |
| P097 | `commonTool/httpClientTransport.RoundTrip` | [commonTool/curl.go:225](./commonTool/curl.go#L225) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P098 | `commonTool/httpClientError.Error` | [commonTool/curl.go:239](./commonTool/curl.go#L239) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/REDIS_SHARDS.md)（接口细节待逐项核对） |
| P099 | `commonTool/httpClientError.Unwrap` | [commonTool/curl.go:240](./commonTool/curl.go#L240) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P100 | `commonTool/FloorDecimal` | [commonTool/decimal_tool.go:27](./commonTool/decimal_tool.go#L27) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/DECIMAL_TOOL.md)（接口细节待逐项核对） |
| P101 | `commonTool/MD5Hex` | [commonTool/hash_tool.go:12](./commonTool/hash_tool.go#L12) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/HASH_TOOL.md)（接口细节待逐项核对） |
| P102 | `commonTool/SHA256Hex` | [commonTool/hash_tool.go:20](./commonTool/hash_tool.go#L20) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/HASH_TOOL.md)（接口细节待逐项核对） |
| P103 | `commonTool/HashPassword` | [commonTool/password_hash.go:69](./commonTool/password_hash.go#L69) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/PASSWORD_HASH.md)（接口细节待逐项核对） |
| P104 | `commonTool/VerifyPassword` | [commonTool/password_hash.go:86](./commonTool/password_hash.go#L86) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除；与P329共用内部PHC解析，原签名、错误优先级及常量时间比较保持 | [组件说明](commonTool/PASSWORD_HASH.md)（接口细节待逐项核对） |
| P105 | `commonTool/GenerateRandomString` | [commonTool/random_string.go:18](./commonTool/random_string.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/RANDOM_STRING.md)（接口细节待逐项核对） |
| P106 | `commonTool/ShardIndexXX` | [commonTool/redis_shards.go:17](./commonTool/redis_shards.go#L17) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/REDIS_SHARDS.md)（接口细节待逐项核对） |
| P107 | `commonTool/ShardTagXX` | [commonTool/redis_shards.go:29](./commonTool/redis_shards.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/REDIS_SHARDS.md)（接口细节待逐项核对） |
| P108 | `commonTool/NewRSASigner` | [commonTool/rsaTool.go:43](./commonTool/rsaTool.go#L43) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/RSA.md)（接口细节待逐项核对） |
| P109 | `commonTool/NewRSAVerifier` | [commonTool/rsaTool.go:77](./commonTool/rsaTool.go#L77) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/RSA.md)（接口细节待逐项核对） |
| P110 | `commonTool/RSASigner.Sign` | [commonTool/rsaTool.go:103](./commonTool/rsaTool.go#L103) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/RSA.md)（接口细节待逐项核对） |
| P111 | `commonTool/RSAVerifier.Verify` | [commonTool/rsaTool.go:118](./commonTool/rsaTool.go#L118) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/PASSWORD_HASH.md)（接口细节待逐项核对） |
| P112 | `commonTool/rsaToolError.Error` | [commonTool/rsaTool.go:178](./commonTool/rsaTool.go#L178) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/REDIS_SHARDS.md)（接口细节待逐项核对） |
| P113 | `commonTool/rsaToolError.Unwrap` | [commonTool/rsaTool.go:179](./commonTool/rsaTool.go#L179) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P114 | `commonTool/NewTimeTool` | [commonTool/time_tool.go:30](./commonTool/time_tool.go#L30) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P115 | `commonTool/TimeTool.DayStart` | [commonTool/time_tool.go:46](./commonTool/time_tool.go#L46) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P116 | `commonTool/TimeTool.YesterdayStart` | [commonTool/time_tool.go:53](./commonTool/time_tool.go#L53) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P117 | `commonTool/TimeTool.MonthStart` | [commonTool/time_tool.go:59](./commonTool/time_tool.go#L59) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P118 | `commonTool/TimeTool.LastMonthStart` | [commonTool/time_tool.go:65](./commonTool/time_tool.go#L65) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P119 | `commonTool/TimeTool.Date` | [commonTool/time_tool.go:71](./commonTool/time_tool.go#L71) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P120 | `commonTool/TimeTool.FormatUnix` | [commonTool/time_tool.go:77](./commonTool/time_tool.go#L77) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P121 | `commonTool/TimeTool.Parse` | [commonTool/time_tool.go:83](./commonTool/time_tool.go#L83) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P122 | `commonTool/TimeTool.DiffSeconds` | [commonTool/time_tool.go:105](./commonTool/time_tool.go#L105) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TIME_TOOL.md)（接口细节待逐项核对） |
| P123 | `commonTool/GenerateTOTPSecret` | [commonTool/totp.go:42](./commonTool/totp.go#L42) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TOTP.md)（接口细节待逐项核对） |
| P124 | `commonTool/BuildTOTPURI` | [commonTool/totp.go:58](./commonTool/totp.go#L58) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TOTP.md)（接口细节待逐项核对） |
| P125 | `commonTool/VerifyTOTP` | [commonTool/totp.go:88](./commonTool/totp.go#L88) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TOTP.md)（接口细节待逐项核对） |
| P126 | `commonTool/VerifyTOTPAt` | [commonTool/totp.go:97](./commonTool/totp.go#L97) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](commonTool/TOTP.md)（接口细节待逐项核对） |
| P127 | `commonTool/NewUUidV7` | [commonTool/uuidv7.go:11](./commonTool/uuidv7.go#L11) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P128 | `configcipher/New` | [configcipher/cipher.go:32](./configcipher/cipher.go#L32) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](configcipher/README.md)（接口细节待逐项核对） |
| P129 | `configcipher/Cipher.Encrypt` | [configcipher/cipher.go:53](./configcipher/cipher.go#L53) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](configcipher/README.md)（接口细节待逐项核对） |
| P130 | `configcipher/Cipher.Decrypt` | [configcipher/cipher.go:68](./configcipher/cipher.go#L68) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](configcipher/README.md)（接口细节待逐项核对） |
| P131 | `ctxMd/SetMdCtxFromOut` | [ctxMd/md.go:8](./ctxMd/md.go#L8) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P132 | `dbM/ConnectMySQL` | [dbM/gormDb.go:19](./dbM/gormDb.go#L19) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P133 | `dbM/mysqlStartupPool.QueryRowContext` | [dbM/gormDb.go:83](./dbM/gormDb.go#L83) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P134 | `dbM/mysqlStartupError.Error` | [dbM/gormDb.go:92](./dbM/gormDb.go#L92) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P135 | `dbM/mysqlStartupError.Unwrap` | [dbM/gormDb.go:96](./dbM/gormDb.go#L96) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P136 | `dbM/NewRedisClient` | [dbM/redis.go:44](./dbM/redis.go#L44) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/REDIS.md)（接口细节待逐项核对） |
| P137 | `dbM/redisStartupError.Error` | [dbM/redis.go:138](./dbM/redis.go#L138) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/REDIS.md)（接口细节待逐项核对） |
| P138 | `dbM/redisStartupError.Unwrap` | [dbM/redis.go:142](./dbM/redis.go#L142) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/REDIS.md)（接口细节待逐项核对） |
| P139 | `dbM/NewSelectDb` | [dbM/selectDb.go:47](./dbM/selectDb.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P140 | `dbM/SelectDb.GetDb` | [dbM/selectDb.go:81](./dbM/selectDb.go#L81) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P141 | `dbM/SelectDb.Close` | [dbM/selectDb.go:107](./dbM/selectDb.go#L107) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](dbM/SELECT_DB.md)（接口细节待逐项核对） |
| P142 | `es/esaws/core/NewEs` | [es/esaws/core/es.go:36](./es/esaws/core/es.go#L36) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P143 | `es/esaws/core/MustNewEs` | [es/esaws/core/es.go:94](./es/esaws/core/es.go#L94) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P144 | `es/esaws/core/Es.OperationContext` | [es/esaws/core/es.go:104](./es/esaws/core/es.go#L104) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P145 | `es/esaws/core/Es.Close` | [es/esaws/core/es.go:123](./es/esaws/core/es.go#L123) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P146 | `es/esaws/core/clientTransport.RoundTrip` | [es/esaws/core/es.go:136](./es/esaws/core/es.go#L136) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P147 | `es/esaws/core/Es.Perform` | [es/esaws/core/es.go:168](./es/esaws/core/es.go#L168) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P148 | `es/esaws/core/operationError.Error` | [es/esaws/core/es.go:186](./es/esaws/core/es.go#L186) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P149 | `es/esaws/core/operationError.Unwrap` | [es/esaws/core/es.go:187](./es/esaws/core/es.go#L187) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P150 | `es/esaws/core/limitedResponseBody.Read` | [es/esaws/core/response.go:54](./es/esaws/core/response.go#L54) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P151 | `es/esaws/core/limitedResponseBody.Close` | [es/esaws/core/response.go:80](./es/esaws/core/response.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P152 | `es/esaws/core/ResponseError.Error` | [es/esaws/core/response.go:100](./es/esaws/core/response.go#L100) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P153 | `es/esaws/core/ResponseError.Unwrap` | [es/esaws/core/response.go:105](./es/esaws/core/response.go#L105) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P154 | `es/esaws/core/ReadResponse` | [es/esaws/core/response.go:115](./es/esaws/core/response.go#L115) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P155 | `es/esaws/core/CheckResponse` | [es/esaws/core/response.go:176](./es/esaws/core/response.go#L176) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P156 | `es/esaws/core/ParseGetResponse` | [es/esaws/core/response.go:193](./es/esaws/core/response.go#L193) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P157 | `es/esaws/core/ParseSearchResponse` | [es/esaws/core/response.go:232](./es/esaws/core/response.go#L232) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P158 | `es/esaws/model/NewEsModel` | [es/esaws/model/es_model.go:28](./es/esaws/model/es_model.go#L28) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P159 | `es/esaws/model/EsModel.GetDb` | [es/esaws/model/es_model.go:33](./es/esaws/model/es_model.go#L33) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P160 | `es/esaws/model/EsModel.IndexAuto` | [es/esaws/model/es_model.go:107](./es/esaws/model/es_model.go#L107) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P161 | `es/esaws/model/EsModel.InsertSchema` | [es/esaws/model/es_model.go:126](./es/esaws/model/es_model.go#L126) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P162 | `es/esaws/model/EsModel.FindOne` | [es/esaws/model/es_model.go:152](./es/esaws/model/es_model.go#L152) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P163 | `es/esaws/model/EsModel.Delete` | [es/esaws/model/es_model.go:173](./es/esaws/model/es_model.go#L173) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P164 | `es/esaws/model/EsModel.UpdateSchema` | [es/esaws/model/es_model.go:194](./es/esaws/model/es_model.go#L194) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P165 | `es/esaws/model/EsModel.Search` | [es/esaws/model/es_model.go:223](./es/esaws/model/es_model.go#L223) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P166 | `es/esaws/model/EsModel.IndexSchema` | [es/esaws/model/es_model.go:250](./es/esaws/model/es_model.go#L250) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P167 | `es/esaws/schema/EsSchema.GetId` | [es/esaws/schema/es_schema.go:7](./es/esaws/schema/es_schema.go#L7) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P168 | `es/esaws/schema/EsSchema.SetId` | [es/esaws/schema/es_schema.go:11](./es/esaws/schema/es_schema.go#L11) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P169 | `es/esv7/core/NewEs` | [es/esv7/core/es.go:33](./es/esv7/core/es.go#L33) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P170 | `es/esv7/core/MustNewEs` | [es/esv7/core/es.go:85](./es/esv7/core/es.go#L85) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P171 | `es/esv7/core/Es.OperationContext` | [es/esv7/core/es.go:95](./es/esv7/core/es.go#L95) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P172 | `es/esv7/core/Es.Close` | [es/esv7/core/es.go:114](./es/esv7/core/es.go#L114) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P173 | `es/esv7/core/clientTransport.RoundTrip` | [es/esv7/core/es.go:127](./es/esv7/core/es.go#L127) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P174 | `es/esv7/core/operationError.Error` | [es/esv7/core/es.go:149](./es/esv7/core/es.go#L149) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P175 | `es/esv7/core/operationError.Unwrap` | [es/esv7/core/es.go:150](./es/esv7/core/es.go#L150) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P176 | `es/esv7/core/limitedResponseBody.Read` | [es/esv7/core/response.go:54](./es/esv7/core/response.go#L54) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P177 | `es/esv7/core/limitedResponseBody.Close` | [es/esv7/core/response.go:80](./es/esv7/core/response.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P178 | `es/esv7/core/ResponseError.Error` | [es/esv7/core/response.go:96](./es/esv7/core/response.go#L96) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P179 | `es/esv7/core/ResponseError.Unwrap` | [es/esv7/core/response.go:101](./es/esv7/core/response.go#L101) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P180 | `es/esv7/core/ReadResponse` | [es/esv7/core/response.go:111](./es/esv7/core/response.go#L111) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P181 | `es/esv7/core/CheckResponse` | [es/esv7/core/response.go:172](./es/esv7/core/response.go#L172) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P182 | `es/esv7/core/ParseGetResponse` | [es/esv7/core/response.go:189](./es/esv7/core/response.go#L189) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P183 | `es/esv7/core/ParseSearchResponse` | [es/esv7/core/response.go:226](./es/esv7/core/response.go#L226) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P184 | `es/esv7/model/NewEsModel` | [es/esv7/model/es_model.go:26](./es/esv7/model/es_model.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P185 | `es/esv7/model/EsModel.GetDb` | [es/esv7/model/es_model.go:29](./es/esv7/model/es_model.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P186 | `es/esv7/model/EsModel.IndexAuto` | [es/esv7/model/es_model.go:98](./es/esv7/model/es_model.go#L98) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P187 | `es/esv7/model/EsModel.InsertSchema` | [es/esv7/model/es_model.go:117](./es/esv7/model/es_model.go#L117) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P188 | `es/esv7/model/EsModel.FindOne` | [es/esv7/model/es_model.go:143](./es/esv7/model/es_model.go#L143) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P189 | `es/esv7/model/EsModel.Delete` | [es/esv7/model/es_model.go:164](./es/esv7/model/es_model.go#L164) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P190 | `es/esv7/model/EsModel.UpdateSchema` | [es/esv7/model/es_model.go:185](./es/esv7/model/es_model.go#L185) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P191 | `es/esv7/model/EsModel.Search` | [es/esv7/model/es_model.go:214](./es/esv7/model/es_model.go#L214) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P192 | `es/esv7/schema/EsSchema.GetId` | [es/esv7/schema/es_schema.go:7](./es/esv7/schema/es_schema.go#L7) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P193 | `es/esv7/schema/EsSchema.SetId` | [es/esv7/schema/es_schema.go:11](./es/esv7/schema/es_schema.go#L11) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P194 | `fieldcipher/New` | [fieldcipher/cipher.go:84](./fieldcipher/cipher.go#L84) | 含KeyId首版v1源码已完成；未构建/测试 | Config新增必填KeyId及独立环境优先，无默认；服务实际配置待接入；未发布/部署 | [组件说明](fieldcipher/README.md)（接口细节待逐项核对） |
| P195 | `fieldcipher/Cipher.Encrypt` | [fieldcipher/cipher.go:125](./fieldcipher/cipher.go#L125) | 含KeyId首版v1源码已完成；未构建/测试 | 首版field:v1:KeyId:数据及标识/用途认证；不兼容无标识草稿；未发布/部署 | [组件说明](fieldcipher/README.md)（接口细节待逐项核对） |
| P196 | `fieldcipher/Cipher.Decrypt` | [fieldcipher/cipher.go:146](./fieldcipher/cipher.go#L146) | 含KeyId首版v1源码已完成；未构建/测试 | 首版field:v1:KeyId:数据及标识/用途认证；不兼容无标识草稿；未发布/部署 | [组件说明](fieldcipher/README.md)（接口细节待逐项核对） |
| P197 | `fieldcipher/Cipher.Index` | [fieldcipher/cipher.go:181](./fieldcipher/cipher.go#L181) | 含KeyId首版v1源码已完成；未构建/测试 | HKDF及HMAC协议/扣减出保持，KeyId不参与检索扣减入；未发布/部署 | [组件说明](fieldcipher/README.md)（接口细节待逐项核对） |
| P198 | `headInfo/NewClientIPResolver` | [headInfo/clientIP.go:16](./headInfo/clientIP.go#L16) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P199 | `headInfo/IsValidBusinessCode` | [headInfo/head.go:33](./headInfo/head.go#L33) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P200 | `headInfo/IsValidDeviceID` | [headInfo/head.go:47](./headInfo/head.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P201 | `headInfo/IsValidSource` | [headInfo/head.go:53](./headInfo/head.go#L53) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P202 | `headInfo/GetHead` | [headInfo/head.go:88](./headInfo/head.go#L88) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P203 | `headInfo/ClientIPResolver.GetHead` | [headInfo/head.go:93](./headInfo/head.go#L93) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P204 | `headInfo/Head.Verify` | [headInfo/head.go:120](./headInfo/head.go#L120) | 源码已补business统一UTF-8/50字符检查；未测试/构建/发布 | 复用内部规则，缺失/空值允许，无新增枚举；R005重复检查已删除；签名与错误出口保持 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P205 | `headInfo/Head.String` | [headInfo/head.go:139](./headInfo/head.go#L139) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P206 | `headInfo/ContextHeadInLog` | [headInfo/head.go:153](./headInfo/head.go#L153) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P207 | `headInfo/GetFullHead` | [headInfo/head.go:183](./headInfo/head.go#L183) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P208 | `headInfo/HeadInMetadata` | [headInfo/head.go:195](./headInfo/head.go#L195) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P209 | `headInfo/GetTokenUid` | [headInfo/headInfo.go:13](./headInfo/headInfo.go#L13) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P210 | `headInfo/GetTokenUidRole` | [headInfo/headInfo.go:19](./headInfo/headInfo.go#L19) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P211 | `headInfo/GetJwtToken` | [headInfo/headInfo.go:24](./headInfo/headInfo.go#L24) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P212 | `headInfo/GetClientIp` | [headInfo/headInfo.go:29](./headInfo/headInfo.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P213 | `headInfo/GetAdminClientIp` | [headInfo/headInfo.go:34](./headInfo/headInfo.go#L34) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P214 | `headInfo/GetUserAgent` | [headInfo/headInfo.go:39](./headInfo/headInfo.go#L39) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P215 | `headInfo/GetVersion` | [headInfo/headInfo.go:44](./headInfo/headInfo.go#L44) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P216 | `headInfo/GetSource` | [headInfo/headInfo.go:50](./headInfo/headInfo.go#L50) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P217 | `headInfo/SetTokenUid` | [headInfo/headInfo.go:57](./headInfo/headInfo.go#L57) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P218 | `headInfo/GetContentLanguage` | [headInfo/headInfo.go:66](./headInfo/headInfo.go#L66) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P219 | `headInfo/GetBusinessCode` | [headInfo/headInfo.go:71](./headInfo/headInfo.go#L71) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P220 | `headInfo/SetBusinessCode` | [headInfo/headInfo.go:77](./headInfo/headInfo.go#L77) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P221 | `headInfo/GetBusiness` | [headInfo/headInfo.go:90](./headInfo/headInfo.go#L90) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P222 | `headInfo/GetOriginHostUrl` | [headInfo/headInfo.go:96](./headInfo/headInfo.go#L96) | 源码声明存在；本轮未运行验证 | R005注册模型直接使用返回值存储/匹配，不再调用registrationDomain；Getter语义及签名不变，未运行验证 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P223 | `headInfo/GetTerminal` | [headInfo/headInfo.go:103](./headInfo/headInfo.go#L103) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P224 | `headInfo/GetTimezone` | [headInfo/headInfo.go:112](./headInfo/headInfo.go#L112) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P225 | `headInfo/GetDeviceId` | [headInfo/headInfo.go:118](./headInfo/headInfo.go#L118) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P226 | `headInfo/GetPath` | [headInfo/headInfo.go:123](./headInfo/headInfo.go#L123) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P227 | `headInfo/NormalizeHTTPHeaders` | [headInfo/httpHeaders.go:32](./headInfo/httpHeaders.go#L32) | 源码已补business统一UTF-8/50字符检查；未测试/构建/发布 | 复用内部规则，缺失/空值允许，无新增枚举；R005重复检查已删除；签名与错误出口保持 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P228 | `headInfo/ContextWithRequestLanguage` | [headInfo/httpHeaders.go:73](./headInfo/httpHeaders.go#L73) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P229 | `headInfo/ContextMetadataInLog` | [headInfo/logKeys.go:25](./headInfo/logKeys.go#L25) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P230 | `headInfo/logFieldsContext.Value` | [headInfo/logKeys.go:69](./headInfo/logKeys.go#L69) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P231 | `headInfo/ValidateMetadata` | [headInfo/metadata.go:34](./headInfo/metadata.go#L34) | 源码已补business统一UTF-8/50字符检查；未测试/构建/发布 | 复用内部规则，缺失/空值允许，无新增枚举；R005重复检查已删除；签名与错误出口保持 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P232 | `headInfo/NewTraceID` | [headInfo/trace.go:32](./headInfo/trace.go#L32) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P233 | `headInfo/GetTrace` | [headInfo/trace.go:43](./headInfo/trace.go#L43) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P234 | `headInfo/ExtractTrace` | [headInfo/trace.go:54](./headInfo/trace.go#L54) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P235 | `headInfo/ExtractRequestTrace` | [headInfo/trace.go:84](./headInfo/trace.go#L84) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P236 | `headInfo/EnsureTrace` | [headInfo/trace.go:112](./headInfo/trace.go#L112) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P237 | `headInfo/SetTrace` | [headInfo/trace.go:137](./headInfo/trace.go#L137) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P238 | `headInfo/SetUserInfo` | [headInfo/userInfo.go:26](./headInfo/userInfo.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P239 | `headInfo/GetUserInfo` | [headInfo/userInfo.go:31](./headInfo/userInfo.go#L31) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P240 | `headInfo/GetAdminUserInfoMap` | [headInfo/userInfo.go:43](./headInfo/userInfo.go#L43) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P241 | `headInfo/GetUserInfoMap` | [headInfo/userInfo.go:50](./headInfo/userInfo.go#L50) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](headInfo/HTTP_HEADERS.md)（接口细节待逐项核对） |
| P242 | `jwtToken/Claims.GetExpirationTime` | [jwtToken/jwt.go:62](./jwtToken/jwt.go#L62) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P243 | `jwtToken/Claims.GetIssuedAt` | [jwtToken/jwt.go:67](./jwtToken/jwt.go#L67) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P244 | `jwtToken/Claims.GetNotBefore` | [jwtToken/jwt.go:72](./jwtToken/jwt.go#L72) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P245 | `jwtToken/Claims.GetIssuer` | [jwtToken/jwt.go:77](./jwtToken/jwt.go#L77) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P246 | `jwtToken/Claims.GetSubject` | [jwtToken/jwt.go:80](./jwtToken/jwt.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P247 | `jwtToken/Claims.GetAudience` | [jwtToken/jwt.go:83](./jwtToken/jwt.go#L83) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P248 | `jwtToken/GenerateToken` | [jwtToken/jwt.go:121](./jwtToken/jwt.go#L121) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P249 | `jwtToken/ParseToken` | [jwtToken/jwt.go:151](./jwtToken/jwt.go#L151) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P250 | `jwtToken/ParseTokenAllowExpired` | [jwtToken/jwt.go:157](./jwtToken/jwt.go#L157) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](jwtToken/README.md)（接口细节待逐项核对） |
| P251 | `language/Load` | [language/config.go:29](./language/config.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](language/README.md)（接口细节待逐项核对） |
| P252 | `language/TranslateMessage` | [language/language.go:11](./language/language.go#L11) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](language/README.md)（接口细节待逐项核对） |
| P253 | `language/SwitchLanguage` | [language/language.go:18](./language/language.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](language/README.md)（接口细节待逐项核对） |
| P254 | `language/localizedJSON.MarshalJSON` | [language/language.go:39](./language/language.go#L39) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](language/README.md)（接口细节待逐项核对） |
| P255 | `logs/NewLogrusWriter` | [logs/logrus.go:18](./logs/logrus.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P256 | `logs/LogrusWriter.Alert` | [logs/logrus.go:29](./logs/logrus.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P257 | `logs/LogrusWriter.Close` | [logs/logrus.go:35](./logs/logrus.go#L35) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P258 | `logs/LogrusWriter.Debug` | [logs/logrus.go:39](./logs/logrus.go#L39) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P259 | `logs/LogrusWriter.Info` | [logs/logrus.go:43](./logs/logrus.go#L43) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P260 | `logs/LogrusWriter.Severe` | [logs/logrus.go:48](./logs/logrus.go#L48) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P261 | `logs/LogrusWriter.Slow` | [logs/logrus.go:52](./logs/logrus.go#L52) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P262 | `logs/LogrusWriter.Stack` | [logs/logrus.go:56](./logs/logrus.go#L56) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P263 | `logs/LogrusWriter.Stat` | [logs/logrus.go:60](./logs/logrus.go#L60) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P264 | `logs/LogrusWriter.Error` | [logs/logrus.go:64](./logs/logrus.go#L64) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P265 | `logs/LogrusWriter.Errorf` | [logs/logrus.go:68](./logs/logrus.go#L68) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P266 | `logs/LogrusWriter.Infof` | [logs/logrus.go:72](./logs/logrus.go#L72) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P267 | `logs/LogrusWriter.Errorv` | [logs/logrus.go:76](./logs/logrus.go#L76) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P268 | `logs/LogrusWriter.Infov` | [logs/logrus.go:80](./logs/logrus.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P269 | `logs/Error` | [logs/logrus.go:95](./logs/logrus.go#L95) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P270 | `logs/Info` | [logs/logrus.go:99](./logs/logrus.go#L99) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P271 | `logs/xcode/ErrHandlerCtx` | [logs/xcode/errHandler.go:13](./logs/xcode/errHandler.go#L13) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P272 | `logs/xcode/FromError` | [logs/xcode/errHandler.go:18](./logs/xcode/errHandler.go#L18) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P273 | `logs/xcode/New` | [logs/xcode/errHandler.go:23](./logs/xcode/errHandler.go#L23) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P274 | `result/HttpSuccessResult` | [result/apiResponse.go:41](./result/apiResponse.go#L41) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](result/README.md)（接口细节待逐项核对） |
| P275 | `result/HttpSuccessResultNotAes` | [result/apiResponse.go:64](./result/apiResponse.go#L64) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](result/README.md)（接口细节待逐项核对） |
| P276 | `result/HttpErrorResult` | [result/apiResponse.go:72](./result/apiResponse.go#L72) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](result/README.md)（接口细节待逐项核对） |
| P277 | `result/HttpErrorResponse` | [result/apiResponse.go:80](./result/apiResponse.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](result/README.md)（接口细节待逐项核对） |
| P278 | `result/Success` | [result/responseBean.go:14](./result/responseBean.go#L14) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](result/README.md)（接口细节待逐项核对） |
| P279 | `result/Error` | [result/responseBean.go:22](./result/responseBean.go#L22) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](result/README.md)（接口细节待逐项核对） |
| P280 | `result/xcode/loginStateError.GRPCStatus` | [result/xcode/common_err.go:26](./result/xcode/common_err.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P281 | `result/xcode/LoginStateCode` | [result/xcode/common_err.go:29](./result/xcode/common_err.go#L29) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P282 | `result/xcode/TokenPermissionDeniedWithMsg` | [result/xcode/common_err.go:41](./result/xcode/common_err.go#L41) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P283 | `result/xcode/TokenNotLoginWithMsg` | [result/xcode/common_err.go:46](./result/xcode/common_err.go#L46) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P284 | `result/xcode/TokenInvalidWithMsg` | [result/xcode/common_err.go:51](./result/xcode/common_err.go#L51) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P285 | `result/xcode/TokenSpecial` | [result/xcode/common_err.go:57](./result/xcode/common_err.go#L57) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P286 | `result/xcode/NewNotifyError` | [result/xcode/common_err.go:67](./result/xcode/common_err.go#L67) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P287 | `result/xcode/NewSpecialError` | [result/xcode/common_err.go:71](./result/xcode/common_err.go#L71) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P288 | `result/xcode/IsSpecialNotifyError` | [result/xcode/common_err.go:84](./result/xcode/common_err.go#L84) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P289 | `result/xcode/IsSpecialCodeError` | [result/xcode/common_err.go:88](./result/xcode/common_err.go#L88) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P290 | `result/xcode/SpecialCodeError.Error` | [result/xcode/common_err.go:98](./result/xcode/common_err.go#L98) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P291 | `result/xcode/SpecialCodeError.Unwrap` | [result/xcode/common_err.go:106](./result/xcode/common_err.go#L106) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P292 | `result/xcode/SpecialCodeError.Code` | [result/xcode/common_err.go:113](./result/xcode/common_err.go#L113) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P293 | `result/xcode/SpecialCodeError.Message` | [result/xcode/common_err.go:117](./result/xcode/common_err.go#L117) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P294 | `result/xcode/SpecialCodeError.GRPCStatus` | [result/xcode/common_err.go:122](./result/xcode/common_err.go#L122) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P295 | `result/xcode/SpecialCodeError.Details` | [result/xcode/common_err.go:126](./result/xcode/common_err.go#L126) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P296 | `result/xcode/SpecialCodeError.Is` | [result/xcode/common_err.go:132](./result/xcode/common_err.go#L132) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P297 | `result/xcode/SpecialCodeError.As` | [result/xcode/common_err.go:139](./result/xcode/common_err.go#L139) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P298 | `result/xcode/ToGRPCStatus` | [result/xcode/grpc.go:22](./result/xcode/grpc.go#L22) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P299 | `result/xcode/FromGRPCError` | [result/xcode/grpc.go:79](./result/xcode/grpc.go#L79) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P300 | `result/xcode/rpcError.GRPCStatus` | [result/xcode/grpc.go:120](./result/xcode/grpc.go#L120) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P301 | `result/xcode/rpcError.Unwrap` | [result/xcode/grpc.go:124](./result/xcode/grpc.go#L124) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P302 | `result/xcode/Code.Error` | [result/xcode/xcode.go:26](./result/xcode/xcode.go#L26) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P303 | `result/xcode/Code.Code` | [result/xcode/xcode.go:34](./result/xcode/xcode.go#L34) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P304 | `result/xcode/Code.Message` | [result/xcode/xcode.go:38](./result/xcode/xcode.go#L38) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P305 | `result/xcode/Code.Details` | [result/xcode/xcode.go:42](./result/xcode/xcode.go#L42) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P306 | `result/xcode/Code.GRPCStatus` | [result/xcode/xcode.go:47](./result/xcode/xcode.go#L47) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P307 | `result/xcode/New` | [result/xcode/xcode.go:51](./result/xcode/xcode.go#L51) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P308 | `result/xcode/NewRpc` | [result/xcode/xcode.go:56](./result/xcode/xcode.go#L56) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P309 | `rpc/interceptors/ClientInterceptor` | [rpc/interceptors/clientInterceptor.go:17](./rpc/interceptors/clientInterceptor.go#L17) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P310 | `rpc/NewClient` | [rpc/rpcClient.go:35](./rpc/rpcClient.go#L35) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](rpc/README.md)（接口细节待逐项核对） |
| P311 | `rpc/MustNewClient` | [rpc/rpcClient.go:80](./rpc/rpcClient.go#L80) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](rpc/README.md)（接口细节待逐项核对） |
| P312 | `rpc/Client.Conn` | [rpc/rpcClient.go:90](./rpc/rpcClient.go#L90) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](rpc/README.md)（接口细节待逐项核对） |
| P313 | `rpc/Client.Close` | [rpc/rpcClient.go:99](./rpc/rpcClient.go#L99) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](rpc/README.md)（接口细节待逐项核对） |
| P314 | `rpc/clientError.Error` | [rpc/rpcClient.go:152](./rpc/rpcClient.go#L152) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](rpc/README.md)（接口细节待逐项核对） |
| P315 | `rpc/clientError.Unwrap` | [rpc/rpcClient.go:153](./rpc/rpcClient.go#L153) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](rpc/README.md)（接口细节待逐项核对） |
| P316 | `xxlJob/NewClient` | [xxlJob/client.go:62](./xxlJob/client.go#L62) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P317 | `xxlJob/Client.Register` | [xxlJob/client.go:73](./xxlJob/client.go#L73) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P318 | `xxlJob/Client.SetLogHandler` | [xxlJob/client.go:118](./xxlJob/client.go#L118) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P319 | `xxlJob/Client.Start` | [xxlJob/client.go:136](./xxlJob/client.go#L136) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P320 | `xxlJob/Client.Stop` | [xxlJob/client.go:211](./xxlJob/client.go#L211) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P321 | `xxlJob/Client.Wait` | [xxlJob/client.go:234](./xxlJob/client.go#L234) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P322 | `xxlJob/operationError.Error` | [xxlJob/client.go:369](./xxlJob/client.go#L369) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P323 | `xxlJob/operationError.Unwrap` | [xxlJob/client.go:370](./xxlJob/client.go#L370) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | [组件说明](xxlJob/README.md)（接口细节待逐项核对） |
| P324 | `xxlJob/demo/TestHandler.Pattern` | [xxlJob/demo/main.go:45](./xxlJob/demo/main.go#L45) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P325 | `xxlJob/demo/TestHandler.Handler` | [xxlJob/demo/main.go:46](./xxlJob/demo/main.go#L46) | 源码声明存在；本轮未运行验证 | 使用方及兼容影响待逐项核对；未删除 | 待补充（组件接口设计未关联） |
| P326 | `commonTool/ValidateInviteCode(value string) error` | [commonTool/invite_code.go:11](./commonTool/invite_code.go#L11) | 源码已完成，未运行测试/构建/发布 | 固定10位ASCII数字；空串非法、保留前导零；失败ErrInvalidInviteCode可errors.Is；R005非空时调用，不查数据库 | [组件说明](commonTool/PASSWORD_HASH.md)（接口细节待逐项核对） |
| P327 | `commonTool/ValidatePassword(password string) error` | [commonTool/password_hash.go:44](./commonTool/password_hash.go#L44) | 源码完成，R005已接入；未测试/构建/发布 | 8～64位ASCII可见字符且含大小写字母与数字，特殊字符可选；失败ErrInvalidPassword可errors.Is；不改写或记录扣减入，不替代哈希核验 | [组件说明](commonTool/PASSWORD_HASH.md)（接口细节待逐项核对） |
| P328 | `commonTool/ValidateUserAccount(value string) error` | [commonTool/user_account.go](commonTool/user_account.go) | 源码完成；H023/R005/R002已接入，未测试/构建/发布 | 4～32位ASCII大小写字母或数字，空串/空白/其他字符拒绝，不裁剪或改写；合法nil，非法ErrInvalidUserAccount可errors.Is识别；不查询唯一性、不套用管理员规则 | 待补充（组件接口设计未关联） |
| P329 | `commonTool/ValidatePasswordHash(encodedHash string) error` | [commonTool/password_hash.go](commonTool/password_hash.go) | 源码完成，R002/R068已接入；未测试/构建/发布 | 固定Argon2id PHC格式合法返回nil，非法ErrInvalidPasswordHash；不裁剪/改写、不执行哈希、不证明答案正确；VerifyPassword共用解析且保持真实计算及返回 | [组件说明](commonTool/PASSWORD_HASH.md)（接口细节待逐项核对） |
| P330 | `commonTool/ValidateEmail(value string) error` | [commonTool/email.go](commonTool/email.go) | 源码完成，R006/R003及user-api H024/H022已接入；未测试/构建/发布 | 普通单ASCII邮箱，非空且最多254字节；合法nil，非法ErrInvalidEmail可errors.Is；不转换大小写/裁剪/查询DNS，不验证验证码、所有权或唯一性；替代normalizeUserEmail格式校验，旧转小写实现已删除 | [公共校验说明](README.md)（接口细节待逐项核对） |
| P331 | `commonTool/ValidateTOTPSecret(secret string) error` | [commonTool/totp.go](commonTool/totp.go) | 源码完成，R052正式Google目标资格已接；R046简化列表已不调用；未测试/构建/发布 | 规范无填充大写Base32、解码至少16字节；合法nil、非法既有ErrInvalidTOTPSecret，不计算/匹配验证码或构造URI，不裁剪/改写/记录秘密 | [组件详细说明](commonTool/TOTP.md) |
| P332 | `commonTool/ValidateTOTPCode(code string) error` | [commonTool/totp.go](commonTool/totp.go) | 源码完成，公共VerifyTOTPAt及当前用户/管理员API/RPC已接入；未测试/构建/发布 | 恰好6位ASCII数字，合法nil、非法ErrInvalidTOTPCode；不裁剪/补零/转换/回显，不验证密钥/时间/消费状态；删除RPC validateGoogleDigits重复实现，HTTP/RPC契约不变 | [完整函数设计](commonTool/TOTP.md#公共验证码格式校验p3322026-12-05源码完成) |
| P333 | `commonTool/NormalizePhoneNumber(phoneCode, phone string) (string, error)` | [commonTool/phone.go](commonTool/phone.go) | 源码完成；Go1.27；未测试/构建/发布 | 严格区号/号码、合计最多15位、国家规则及E164完全往返；合法返回+区号号码及nil，非法空串及ErrInvalidPhoneNumber；不修正扣减入或查所有权，短信RPC接入待合同确认 | [完整定义](README.md#phone-normalization) |


## 兼容及清理说明

现行模块为github.com/K7mQ2vR9/base-pkg，旧模块路径不恢复。GetAdminUserInfoMap/GetUserInfoMap、公共响应、Trace及RPC准入的最新规则见现有组件指南；已删除入口以旧开发记录/迁移说明为准，不据命名相近推定可替换。删除公共函数前核对平台各服务及外部模块使用、发布版本和文档，不因当前仓库未引用就断言无人使用。该段为清单初始化时的盘点说明；2026-12-03仅fieldcipher按下文首批范围完成源码改造，其他组件状态不据此改变，未生成代码或运行测试。


## fieldcipher首版v1实现状态（含KeyId，源码已完成，未测试/发布）

P194～P197的New、Cipher.Encrypt/Decrypt/Index签名保持。Config已增加KeyId string，1～32位ASCII字母/数字/下划线/中划线且区分大小写；SENSITIVE_FIELDS_KEY_ID环境优先，存在但空/非法不回退，未设置才读配置，无默认值。主密钥KeyBase64及其环境优先规则保持，实例不热更新。

已实现field:v1:keyId:RawStdBase64(nonce|ciphertext|tag)，AAD为固定field:v1:和各自uint64BE字节长度分帧的KeyId/purpose。AES-GCM、随机nonce、HKDF和HMAC保持；KeyId不进入派生或索引扣减入。标识缺失/不匹配、格式或认证失败统一ErrInvalidCiphertext，不返回部分明文；其余错误沿原分类。

本次只完成公共组件源码、gofmt及引用核对，未测试、构建、运行范例或服务，未操作数据库/实际密文或发布。业务服务实际配置本轮未改，启动须在配置或环境提供KeyId。当前未发布到v0.1.0，不将源码完成等同部署可用；完整接入说明见[fieldcipher](fieldcipher/README.md)，用户规则及首批交付范围见[user-rpc设计7.125](../user-rpc/USER_REGISTRATION_LOGIN_DESIGN.md)。

## 2026-12-03 邀请码公共校验

新增ValidateInviteCode及固定错误ErrInvalidInviteCode，当前仅工作区源码实现，未发布。可选字段在非空时调用；真实存在、本站归属及邀请资格仍由RPC判断，不用格式合法替代业务校验。R005删除原内联十位数字循环，改公共函数。仅gofmt及源码维护，无测试/构建/运行验证。密码实际性公共函数的提案用户要求调整，具体调整尚未说明，没有新增该函数或改变HashPassword/VerifyPassword。

## 2026-12-03 公共密码及邀请码接入注册

用户明确要求将两项公共函数接入RegisterByAccount，按现有已确认密码规则完成ValidatePassword及ErrInvalidPassword；公共邀请码继续P326。R005删除内联密码检查，格式错误仍InvalidArgument并使用纯校验函数的固定公开提示；HashPassword/VerifyPassword职责不变。此前“等待密码公共函数调整”记录为当时状态，以本次接入为准。本轮仅源码/注释/文档和gofmt，未测试/构建/生成代码/迁移/发布；不批量调整其他业务调用。

## 2026-12-03 business校验统一Head

注册模型原UTF-8/50字符检查移至Head内部统一函数，NormalizeHTTPHeaders/Head.Verify/ValidateMetadata三入口调用；没有新增公开函数/常量或更改签名，总导出数量保持327。business缺失/空允许，原有HTTP单值结构、白名单/GET规则及HTTP400/RPC InvalidArgument错误出口保持；GetBusiness仍仅取值。HTTP/RPC指南、全局规范和R005调用说明同步，仅gofmt及源码维护，未测试/构建/生成协议/数据库操作或发布。
