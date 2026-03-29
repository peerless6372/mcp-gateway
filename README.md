# MCP Gateway 🚀

> 让传统 REST API 快速接入 AI 工作流的轻量级网关

[![Go Report Card](https://goreportcard.com/badge/github.com/peerless6372/mcp-gateway)](https://goreportcard.com/report/github.com/peerless6372/mcp-gateway)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 📖 简介

MCP (Model Context Protocol) 网关是一个轻量级的中间件，帮助开发者将现有的 REST API 快速转换为 AI 模型可调用的工具。

### 核心特性

- 🔌 **零代码接入** - 通过配置文件即可将 REST API 暴露为 MCP 工具
- 🚀 **高性能** - Go 实现，单实例支持 10000+ QPS
- 🛡️ **安全可控** - 支持 API Key 认证、速率限制、请求审计
- 🌏 **国内优化** - 原生支持通义、智谱、Kimi 等国内大模型
- 📦 **开箱即用** - 单一二进制文件，无需额外依赖

## 🚀 快速开始

### 安装

```bash
# 从源码安装
go install github.com/peerless6372/mcp-gateway@latest

# 或下载预编译二进制
wget https://github.com/peerless6372/mcp-gateway/releases/latest/download/mcp-gateway-linux-amd64
chmod +x mcp-gateway-linux-amd64
```

### 配置

创建 `config.yaml`：

```yaml
server:
  port: 8080

models:
  - name: qwen
    provider: bailian
    api_key: ${BAILIAN_API_KEY}
    
  - name: glm
    provider: zhipu
    api_key: ${ZHIPU_API_KEY}

tools:
  - name: weather
    description: 查询天气
    endpoint: https://api.wttr.in/{location}
    method: GET
    params:
      - name: location
        type: string
        required: true
        description: 城市名称
```

### 运行

```bash
export BAILIAN_API_KEY=your_api_key
./mcp-gateway --config config.yaml
```

## 📋 使用示例

### 通过 MCP 客户端调用

```python
from mcp import Client

client = Client("http://localhost:8080/mcp")
result = client.call_tool("weather", {"location": "beijing"})
print(result)
```

### 在 AI 对话中使用

```
用户：北京今天天气怎么样？
AI: [自动调用 weather 工具] 北京今天晴朗，气温 15-25°C...
```

## 🔧 配置说明

### 支持的模型提供商

| 提供商 | 配置名 | 文档 |
|--------|--------|------|
| 通义千问 | bailian | [文档](https://help.aliyun.com/zh/dashscope/) |
| 智谱 AI | zhipu | [文档](https://open.bigmodel.cn/) |
| Kimi | moonshot | [文档](https://platform.moonshot.cn/) |
| OpenAI | openai | [文档](https://platform.openai.com/) |

### 工具配置

```yaml
tools:
  - name: tool_name
    description: 工具描述（AI 会基于此理解工具用途）
    endpoint: API 端点
    method: HTTP 方法
    headers:
      Authorization: Bearer ${API_KEY}
    params:
      - name: 参数名
        type: string|number|boolean|array
        required: true|false
        description: 参数描述
        default: 默认值
```

## 📊 性能指标

| 指标 | 数值 |
|------|------|
| 单实例 QPS | 10,000+ |
| 平均延迟 | < 5ms |
| 内存占用 | < 50MB |
| 并发连接 | 1,000+ |

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

## 📬 联系方式

- GitHub: [@peerless6372](https://github.com/peerless6372)
- 项目地址：https://github.com/peerless6372/mcp-gateway

---

**Star ⭐ 这个项目，获取更多更新！**
