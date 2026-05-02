name: taskflow
description: 当工作应该跨越一个或多个分离任务但仍然表现为具有单一所有者上下文的一个作业时使用。TaskFlow 是 Lobster、ACPX、插件或普通代码等创作层下的持久流程底层。将条件逻辑保留在调用者中；使用 TaskFlow 进行流程标识、子任务链接、等待状态、版本检查的变更以及用户面向的出现。
metadata: { "openclaw": { "emoji": "🪝" } }

---

# TaskFlow

当作业需要在一个提示或一个分离运行之外继续存在，但你仍然希望有一个所有者会话、一个返回上下文和一个检查或恢复工作的地方时，使用 TaskFlow。

## 何时使用

- 具有一个所有者的多步骤后台工作
- 等待分离的 ACP 或子代理任务的工作
- 可能需要向所有者发出一个明确更新的作业
- 在步骤之间需要小的持久状态的作业
- 必须能够在重启和版本冲突中干净地生存的插件或工具工作

## TaskFlow 负责的内容

- 流程标识
- 所有者会话和请求者来源
- `currentStep`、`stateJson` 和 `waitJson`
- 链接的子任务及其父流程 ID
- 完成、失败、取消、等待和阻塞状态
- 冲突安全变更的版本跟踪

它**不**负责分支或业务逻辑。将这些放在 Lobster、acpx 或调用代码中。

## 当前运行时形状

规范的插件/运行时入口点：

- `api.runtime.tasks.flow`
- `api.runtime.taskFlow` 仍然作为别名存在，但 `api.runtime.tasks.flow` 是规范形状

绑定：

- 当你已经有带有 `sessionKey` 的可信工具上下文时，使用 `api.runtime.tasks.flow.fromToolContext(ctx)`
- 当你的绑定层已经解析了会话和传递上下文时，使用 `api.runtime.tasks.flow.bindSession({ sessionKey, requesterOrigin })`

托管流程生命周期：

1. `createManaged(...)`
2. `runTask(...)`
3. 当等待人员或外部系统时，使用 `setWaiting(...)`
4. 当工作可以继续时，使用 `resume(...)`
5. `finish(...)` 或 `fail(...)`
6. 当整个作业应该停止时，使用 `requestCancel(...)` 或 `cancel(...)`

## 设计约束

- 当你的代码拥有编排时，使用**托管** TaskFlow。
- 单任务**镜像**流程由核心运行时为分离的 ACP/子代理工作创建；此技能主要关于托管流程。
- 将 `stateJson` 视为持久状态包。没有单独的 `setFlowOutput` 或 `appendFlowOutput` API。
- 创建后的每个变更方法都经过版本检查。每次成功变更后，携带最新的 `flow.revision`。
- `runTask(...)` 将子任务链接到流程。当你想要父编排时，使用它而不是手动创建分离任务。

## 示例形状

```ts
const taskFlow = api.runtime.tasks.flow.fromToolContext(ctx);

const created = taskFlow.createManaged({
  controllerId: "my-plugin/inbox-triage",
  goal: "triage inbox",
  currentStep: "classify",
  stateJson: {
    businessThreads: [],
    personalItems: [],
    eodSummary: [],
  },
});

const classify = taskFlow.runTask({
  flowId: created.flowId,
  runtime: "acp",
  childSessionKey: "agent:main:subagent:classifier",
  runId: "inbox-classify-1",
  task: "Classify inbox messages",
  status: "running",
  startedAt: Date.now(),
  lastEventAt: Date.now(),
});

if (!classify.created) {
  throw new Error(classify.reason);
}

const waiting = taskFlow.setWaiting({
  flowId: created.flowId,
  expectedRevision: created.revision,
  currentStep: "await_business_reply",
  stateJson: {
    businessThreads: ["slack:thread-1"],
    personalItems: [],
    eodSummary: [],
  },
  waitJson: {
    kind: "reply",
    channel: "slack",
    threadKey: "slack:thread-1",
  },
});

if (!waiting.applied) {
  throw new Error(waiting.code);
}

const resumed = taskFlow.resume({
  flowId: waiting.flow.flowId,
  expectedRevision: waiting.flow.revision,
  status: "running",
  currentStep: "finalize",
  stateJson: waiting.flow.stateJson,
});

if (!resumed.applied) {
  throw new Error(resumed.code);
}

taskFlow.finish({
  flowId: resumed.flow.flowId,
  expectedRevision: resumed.flow.revision,
  stateJson: resumed.flow.stateJson,
});
```

## 将条件保持在运行时之上

使用流程运行时进行状态和任务链接。将决策保留在创作层：

- `business` → 发布到 Slack 并等待
- `personal` → 立即通知所有者
- `later` → 附加到日终摘要桶

## 操作模式

- 仅存储恢复所需的最小状态。
- 将人类可读的等待原因放在 `blockedSummary` 中，或将结构化等待元数据放在 `waitJson` 中。
- 当编排器需要子工作的紧凑健康视图时，使用 `getTaskSummary(flowId)`。
- 当调用者希望流程立即停止调度时，使用 `requestCancel(...)`。
- 当你也希望取消活动的链接子任务时，使用 `cancel(...)`。

## 示例

- 参见 `skills/taskflow/examples/inbox-triage.lobster`
- 参见 `skills/taskflow/examples/pr-intake.lobster`
- 参见 `skills/taskflow-inbox-triage/SKILL.md` 了解具体的路由模式
