# 网页使用说明

基于 Gin 框架的可视化展示网页：按**用户 → 记录 → 环节 → 内容 → 信息**的层级组织数据，用于查看同一内容在一条记录中多个环节里的顺序、字段差异以及增删变化。

---

## 目录

- [1. 概述](#1-概述)
- [2. 数据模型](#2-数据模型)
- [3. 快速启动](#3-快速启动)
- [4. 页面与路由](#4-页面与路由)
- [5. 核心功能](#5-核心功能)
- [6. 如何扩展数据](#6-如何扩展数据)
- [7. 代码结构](#7-代码结构)

---

## 1. 概述

这个网页解决一类特定的展示需求：

- 一个**用户**有若干条**记录**。
- 每条记录包含多个**环节**，环节是可配置、可扩展的。
- 每个环节内有若干**内容**，内容按顺序排列。
- **同一个内容**在不同环节中：
  - 顺序可以不同；
  - 可能**消失**（某些环节里没有它）；
  - 附带的**信息字段**（如"负责人/进度/评分/备注"）可以完全不同，字段集合本身也可扩展。

网页让你可以：

1. 通过用户 ID 搜索到该用户的所有记录；
2. 进入某条记录，查看所有环节 + 记录内出现过的所有内容（合并去重派生）；
3. 进入某个环节，按顺序查看该环节内的内容与信息（核心字段优先展示，其余悬停查看）；
4. 进入某个内容，按环节顺序查看该内容的位置与信息变化（含"此环节缺席"标记）。

---

## 2. 数据模型

```
Store                     （顶层容器，全局）
 └── User (ID)
      └── Record (ID)
           └── Stage (ID, Name, Order)
                └── Item (ContentID, Order, Info: map[string]any)
```

| 类型 | 关键字段 | 说明 |
|---|---|---|
| `User` | `ID` | 用户标识，无名称 |
| `Record` | `ID` | 记录标识，无名称 |
| `Stage` | `ID`, `Name`, `Order` | 环节有可读名称；`Order` 决定记录内环节顺序 |
| `Item` | `ContentID`, `Order`, `Info` | 某内容在某环节的一次出现；`Info` 是任意 key/value，字段可自由扩展 |
| `Content` | `ID` | **不预设**；由一条记录下所有环节的 `Item.ContentID` 聚合去重派生 |

关键设计点：
- **内容 (`Content`) 是派生的**。你不用单独登记一份"内容列表"，只要某环节里出现了某 `ContentID`，它就会出现在派生集合里。
- **信息是 per-(Stage, Content) 的**。同一个 `ContentID` 在不同环节的 `Item.Info` 完全独立。

---

## 3. 快速启动

### 依赖

- Go 1.23+
- `github.com/gin-gonic/gin`

### 启动步骤

在项目根目录（`E:/code/go/test`）下执行：

```bash
go get github.com/gin-gonic/gin
go mod tidy
go run .
```

看到日志 `listening on http://localhost:8080` 后，浏览器打开 <http://localhost:8080>。

> ⚠️ 必须在项目根目录启动：模板通过 `web/templates/*.html` 相对路径加载。

---

## 4. 页面与路由

| 路径 | 页面 | 作用 |
|---|---|---|
| `GET /` | 搜索首页 | 输入用户 ID 进行搜索 |
| `GET /search?uid=...` | 搜索处理 | 命中 → 跳转；未命中 → 首页红色提示 |
| `GET /users/:uid` | 用户详情 | 列出该用户的所有记录 |
| `GET /users/:uid/records/:rid` | 记录概览 | 列出记录的所有环节 + 派生的内容集合 |
| `GET /users/:uid/records/:rid/stages/:sid` | 环节详情 | 按顺序列出该环节内的内容及 Info |
| `GET /users/:uid/records/:rid/contents/:cid` | 内容跨环节视图 | 按环节顺序展示该内容的位置和 Info（含缺席） |

### 页面流程示例

假设搜索用户 `u1`：

1. 首页输入 `u1` → 跳转 `/users/u1`。
2. 看到两条记录卡片 `#r1` `#r2`，点 `#r1` → `/users/u1/records/r1`。
3. 看到 3 个环节（立项 / 评审 / 执行）和 4 个派生内容（`#c1 #c2 #c3 #c4`）。
4. 点环节「评审」→ 按 Order 看到 `c2 → c1 → c3`（注意与「立项」的顺序不同）。
5. 回退点内容 `#c1` → 依次看到 `c1` 在立项（位置 1）、评审（位置 2）、执行（位置 1）的 Info 变化。
6. 再点 `#c4` → 可以看到它**只在"立项"出现**，其余环节标红 "此环节不包含该内容"。

---

## 5. 核心功能

### 5.1 按用户 ID 搜索

首页只有一个搜索框：

- 表单以 `GET /search?uid=...` 提交。
- 命中 → `302` 到 `/users/:uid`。
- 未命中 → 停留首页并显示 `未找到用户 #xxx`。

样例数据内可用的用户 ID：`u1`、`u2`。

### 5.2 核心字段与悬停展开

环节和内容页的 Info 表会被分成两部分：

- **核心字段**：默认直接展示。
- **其余字段**：默认隐藏；鼠标悬停在内容卡片上时，以浮层（popover）形式展开。

核心字段**全局可配置**，在 `web/sample.go` 里：

```go
s.SetCoreFields([]string{"负责人", "进度"})
```

修改这一行即可改变默认展示的字段及其顺序。只要 Info 里存在这些 key，就会按这个顺序展示；不存在则自动跳过。其余字段以字典序出现在悬停浮层中。

### 5.3 内容集合自动派生

你无须维护一份"所有内容"列表。系统会扫描一条记录下所有 `Stage.Items`，按 `ContentID` 去重得到内容集合。

这意味着：
- 只要在任一环节加入 `Item{ContentID: "x"}`，`x` 就会自动出现在内容列表和跨环节视图里。
- 从所有环节中删除某内容，它自然从派生集合消失。

### 5.4 跨环节追踪

内容详情页（`/contents/:cid`）对本记录每个环节都产出一条记录：

- 出现 → 显示「位置 N」+ 核心 Info 表（+ 悬停浮层）；
- 未出现 → 红色标注「此环节不包含该内容」。

---

## 6. 如何扩展数据

所有示例数据在 `web/sample.go` 的 `SeedSample(s *Store)` 里一次性构造。典型扩展模式：

### 6.1 新增一个用户

```go
u := NewUser("u3")
s.AddUser(u)
```

### 6.2 给用户新增一条记录

```go
r := NewRecord("r99")
u.AddRecord(r)
```

### 6.3 在记录里新增一个环节

```go
r.AddStage(&Stage{
    ID:    "s_new",
    Name:  "验收",
    Order: 4, // 决定在该记录中的环节顺序
    Items: []Item{
        {
            ContentID: "c1",
            Order:     1, // 决定在该环节中的内容顺序
            Info: map[string]interface{}{
                "负责人": "张三",
                "进度":  "100%",
                "满意度": 5,
            },
        },
    },
})
```

### 6.4 让某个内容"消失"或"改变顺序"

- **消失**：在后续环节中不再加入该 `ContentID` 即可；内容详情页会自动把该环节标红。
- **改变顺序**：同一个 `ContentID` 在不同环节里给不同的 `Item.Order` 即可。

### 6.5 扩展信息字段

`Info` 是 `map[string]interface{}`，**没有任何字段约束**。你可以自由加 key：

```go
Info: map[string]interface{}{
    "负责人":   "张三",
    "预算":    100000,
    "风险":    "低",
    "自定义X":  []string{"a", "b"},
    "时间戳":   "2025-01-01",
}
```

若新字段需要默认可见，在 `SetCoreFields` 中加入：

```go
s.SetCoreFields([]string{"负责人", "进度", "风险"})
```

### 6.6 样例数据一览

| 用户 | 记录 | 环节 | 内容 |
|---|---|---|---|
| `u1` | `r1` | 立项(s1) / 评审(s2) / 执行(s3) | `c1 c2 c3 c4`（c4 仅在立项） |
| `u1` | `r2` | 初评(s1) / 复评(s2) | `x1 x2`（x2 仅在初评） |
| `u2` | `r3` | 准备(s1) / 执行(s2) | `t1 t2` |

---

## 7. 代码结构

```
E:/code/go/test/
├── main.go                 入口；实例化 Store，调用 SeedSample，启动 Gin
├── go.mod
└── web/
    ├── models.go           Content / Item / Stage 类型
    ├── user.go             User 类型 + 记录集合方法
    ├── record.go           Record 类型 + 环节/内容相关方法
    │                        （SortedStages / DerivedContents / HasContent
    │                         / StageItems / OccurrencesOf）
    ├── store.go            顶层 Store；用户查找；核心字段配置
    ├── sample.go           示例数据，扩展自己的数据在这里改
    ├── handlers.go         Gin 处理函数 + sortedKeys 辅助
    ├── server.go           路由装配 + 模板函数注册（coreKeys / restKeys）
    └── templates/
        ├── index.html      首页搜索框
        ├── user.html       用户的记录列表
        ├── record.html     记录概览（环节 + 派生内容）
        ├── stage.html      环节详情（按顺序的内容 + Info）
        └── content.html    内容跨环节视图
```

### 模板辅助函数

在 `web/server.go` 注册：

| 函数 | 作用 |
|---|---|
| `sortedKeys` | 对任意 `map[string]interface{}` 返回字典序的 key 列表 |
| `coreKeys`   | 按 `Store.CoreFields` 配置顺序，返回 Info 里实际存在的核心 key |
| `restKeys`   | 返回 Info 里的非核心 key，字典序 |

### 路由（`web/server.go`）

```go
r.GET("/",                                             h.Index)
r.GET("/search",                                       h.Search)
r.GET("/users/:uid",                                   h.UserDetail)
r.GET("/users/:uid/records/:rid",                      h.RecordDetail)
r.GET("/users/:uid/records/:rid/stages/:sid",          h.StageDetail)
r.GET("/users/:uid/records/:rid/contents/:cid",        h.ContentAcross)
```

---

## 8. 常见问题

**Q: `/contents/c1` 或其他页面空白？**
多半是模板里引用了不存在的字段（比如去掉 `.User.Name` 后还有漏改处）。查看 `go run` 的日志会看到 `template: can't evaluate field ...` 错误。

**Q: `go run .` 报找不到模板？**
确认启动目录是项目根 `E:/code/go/test`，不是 `web/`；`LoadHTMLGlob("web/templates/*.html")` 用的是相对路径。

**Q: 如何改监听端口？**
在 `main.go` 把 `r.Run(":8080")` 改成期望端口，比如 `r.Run(":9000")`。
