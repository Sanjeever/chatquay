```mermaid
flowchart LR
    A[开始] --> B([结束])
```

```mermaid
sequenceDiagram
    autonumber
    participant U as 用户
    participant S as 服务
    U->>S: 提交
    alt 可用
        S-->>U: 完成
    else 忙碌
        S-->>U: 稍后重试
    end
    Note over U,S: 请求完成
```

```mermaid
classDiagram
    class Shape {
        <<abstract>>
        +area() double
    }
    Shape <|-- Circle
```

```mermaid
stateDiagram-v2
    [*] --> 已创建
    已创建 --> 已完成 : 确认
    已完成 --> [*]
```

```mermaid
erDiagram
    TEAM ||--o{ MEMBER : includes
    MEMBER {
        int id PK
        string name
    }
```

```mermaid
gantt
    title 项目进度
    dateFormat YYYY-MM-DD
    section 设计
    调研 :done, survey, 2026-01-01, 3d
    评审 :after survey, 2d
```

```mermaid
pie showData
    title 票数
    "同意" : 8
    "弃权" : 2
```

```mermaid
mindmap
  root((工具))
    编辑
    搜索
```

```mermaid
gitGraph
    commit id: "start"
    branch review
    commit id: "fix"
    checkout main
    merge review
```

```mermaid
journey
    title 审批流程
    section 处理
      提交: 4: 用户
      审核: 3: 管理员
```

```mermaid
timeline
    title 发布历史
    2025 : 测试
    2026 : 发布
```

```mermaid
quadrantChart
    title 工作计划
    x-axis 成本低 --> 成本高
    y-axis 价值低 --> 价值高
    搜索: [0.3, 0.8]
```
