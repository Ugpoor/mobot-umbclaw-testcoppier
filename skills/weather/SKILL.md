---
name: weather
description: "通过 wttr.in 或 Open-Meteo 获取当前天气和预报。使用场景：用户询问任何地点的天气、温度或预报。不用于：历史天气数据、严重天气警报或详细的气象分析。无需 API 密钥。"
homepage: https://wttr.in/:help
metadata:
  {
    "openclaw":
      {
        "emoji": "☔",
        "requires": { "bins": ["curl"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "curl",
              "bins": ["curl"],
              "label": "安装 curl (brew)",
            },
          ],
      },
  }
---

# 天气技能

获取当前天气状况和预报。

## 何时使用

✅ **使用此技能的情况：**

- "天气怎么样？"
- "今天/明天会下雨吗？"
- "[城市]的温度"
- "一周的天气预报"
- 旅行计划天气检查

## 何时不使用

❌ **不要使用此技能的情况：**

- 历史天气数据 → 使用天气档案/API
- 气候分析或趋势 → 使用专业数据源
- 超本地小气候数据 → 使用本地传感器
- 严重天气警报 → 查看官方 NWS 来源
- 航空/海洋天气 → 使用专业服务（METAR 等）

## 位置

天气查询中始终包含城市、地区或机场代码。

## 命令

### 当前天气

```bash
# 单行摘要
curl "wttr.in/London?format=3"

# 详细当前状况
curl "wttr.in/London?0"

# 特定城市
curl "wttr.in/New+York?format=3"
```

### 预报

```bash
# 3天预报
curl "wttr.in/London"

# 周预报
curl "wttr.in/London?format=v2"

# 特定日期（0=今天，1=明天，2=后天）
curl "wttr.in/London?1"
```

### 格式选项

```bash
# 单行格式
curl "wttr.in/London?format=%l:+%c+%t+%w"

# JSON 输出
curl "wttr.in/London?format=j1"

# PNG 图片
curl "wttr.in/London.png"
```

### 格式代码

- `%c` — 天气状况表情符号
- `%t` — 温度
- `%f` — "感觉像"
- `%w` — 风力
- `%h` — 湿度
- `%p` — 降水量
- `%l` — 位置

## 快速响应

**"天气怎么样？"**

```bash
curl -s "wttr.in/London?format=%l:+%c+%t+(feels+like+%f),+%w+wind,+%h+humidity"
```

**"会下雨吗？"**

```bash
curl -s "wttr.in/London?format=%l:+%c+%p"
```

**"周末预报"**

```bash
curl "wttr.in/London?format=v2"
```

## 注意事项

- 无需 API 密钥（使用 wttr.in）
- 有速率限制；不要发送垃圾请求
- 适用于大多数全球城市
- 支持机场代码：`curl wttr.in/ORD`
