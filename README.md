# 腾讯云 IM Go SDK

## 简介

基于腾讯云 IM REST API 开发的 Go SDK，支持账号管理、单聊消息、资料管理、关系链管理、群组管理、全局禁言等核心功能。

## 特性

- ✅ 使用官方 [UserSig 生成库](https://github.com/tencentyun/tls-sig-api-v2-golang)
- ✅ 支持多区域接入
- ✅ 完善的错误处理
- ✅ 结构清晰的模块化设计

## 安装

```bash
go get github.com/liupengfei97/tencent-im-go
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/liupengfei97/tencent-im-go"
    "github.com/liupengfei97/tencent-im-go/account"
    "github.com/liupengfei97/tencent-im-go/message"
)

func main() {
    // 创建配置
    config := im.NewConfig(
        1400000000,        // AppID
        "admin",           // 管理员账号
        "your-secret-key", // SecretKey
        im.RegionChina,    // 区域
    )
    
    // 创建客户端
    client, err := im.New(config)
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // 导入账号
    accountResp, err := client.Account().Import(ctx, &account.ImportRequest{
        UserID: "test_user",
        Nick:   "Test User",
    })
    if err != nil {
        log.Printf("Import failed: %v", err)
    } else {
        fmt.Printf("Import success: %+v\n", accountResp)
    }

    // 发送单聊消息
    msgResp, err := client.Message().SendC2C(ctx, &message.SendC2CRequest{
        FromAccount: "admin",
        ToAccount:   "test_user",
        MsgRandom:   12345,
        MsgBody: []message.MsgBody{
            {
                MsgType: "TIMTextElem",
                MsgContent: message.MsgContent{Text: "Hello, World!"},
            },
        },
    })
    if err != nil {
        log.Printf("Send message failed: %v", err)
    } else {
        fmt.Printf("Send message success: %+v\n", msgResp)
    }
}
```

## 项目结构

```
tencent-im-sdk/
├── config.go          # 配置管理
├── client.go          # 核心客户端
├── errors.go          # 错误定义
├── response.go        # 响应基类
├── userSig/           # UserSig 生成
├── account/           # 账号管理
├── message/           # 单聊消息
├── profile/           # 资料管理
├── sns/               # 关系链管理
├── group/             # 群组管理
├── mute/              # 全局禁言
└── example/           # 使用示例
```

## API 支持

### 账号管理
- 导入账号
- 批量导入账号
- 删除账号
- 查询账号
- 失效账号登录状态
- 查询账号在线状态

### 单聊消息
- 单发单聊消息
- 批量发单聊消息
- 导入单聊消息
- 查询单聊消息
- 撤回单聊消息
- 设置单聊消息已读
- 修改单聊历史消息

### 资料管理
- 设置资料
- 拉取资料

### 关系链管理
- 好友管理（添加、删除、查询）
- 黑名单管理
- 分组管理

### 群组管理
- 创建群组
- 获取群信息
- 群成员管理
- 发送群消息
- 解散群组
- 等等...

### 全局禁言
- 设置全局禁言
- 查询全局禁言

## 配置说明

### 区域支持

- `RegionChina` - 中国
- `RegionSingapore` - 新加坡
- `RegionSeoul` - 首尔
- `RegionTokyo` - 东京
- `RegionFrankfurt` - 法兰克福
- `RegionSilicon` - 硅谷
- `RegionJakarta` - 雅加达

### 配置选项

```go
type Config struct {
    AppID      int64    // AppID（必需）
    AdminID    string   // 管理员账号（必需）
    SecretKey  string   // SecretKey（必需）
    Region     Region   // 区域
    Timeout    time.Duration
    UserSigExpire uint32 // UserSig 有效期（默认180天）
}
```

## 许可证

MIT License
