import {
  createAllowFromSection,
  createStandardChannelSetupStatus,
  createTopLevelChannelDmPolicy,
} from "openclaw/plugin-sdk/setup";
import {
  isLineConfigured,
  listLineAccountIds,
  parseLineAllowFromId,
  patchLineAccountConfig,
} from "./setup-core.js";
import {
  DEFAULT_ACCOUNT_ID,
  formatDocsLink,
  resolveLineAccount,
  setSetupChannelEnabled,
  splitSetupEntries,
  type ChannelSetupDmPolicy,
  type ChannelSetupWizard,
} from "./setup-runtime-api.js";

const channel = "line" as const;

const LINE_SETUP_HELP_LINES = [
  "1) 打开 LINE 开发者控制台并创建或选择一个 Messaging API 渠道",
  "2) 复制渠道访问令牌和渠道密钥",
  "3) 在 Messaging API 设置中启用 Use webhook",
  "4) 将 webhook 指向 https://<gateway-host>/line/webhook",
  `文档：${formatDocsLink("/channels/line", "channels/line")}`,
];

const LINE_ALLOW_FROM_HELP_LINES = [
  "通过用户 ID 允许 LINE 私信。",
  "LINE ID 区分大小写。",
  "示例：",
  "- U1234567890abcdef1234567890abcdef",
  "- line:user:U1234567890abcdef1234567890abcdef",
  "多个条目：用逗号分隔。",
  `文档：${formatDocsLink("/channels/line", "channels/line")}`,
];

const lineDmPolicy: ChannelSetupDmPolicy = createTopLevelChannelDmPolicy({
  label: "LINE",
  channel,
  policyKey: "channels.line.dmPolicy",
  allowFromKey: "channels.line.allowFrom",
  getCurrent: (cfg) => cfg.channels?.line?.dmPolicy ?? "pairing",
});

export { lineSetupAdapter } from "./setup-core.js";

export const lineSetupWizard: ChannelSetupWizard = {
  channel,
  status: createStandardChannelSetupStatus({
    channelLabel: "LINE",
    configuredLabel: "已配置",
    unconfiguredLabel: "需要令牌 + 密钥",
    configuredHint: "已配置",
    unconfiguredHint: "需要令牌 + 密钥",
    configuredScore: 1,
    unconfiguredScore: 0,
    includeStatusLine: true,
    resolveConfigured: ({ cfg }) =>
      listLineAccountIds(cfg).some((accountId) => isLineConfigured(cfg, accountId)),
    resolveExtraStatusLines: ({ cfg }) => [`账号: ${listLineAccountIds(cfg).length || 0}`],
  }),
  introNote: {
    title: "LINE 消息 API",
    lines: LINE_SETUP_HELP_LINES,
    shouldShow: ({ cfg, accountId }) => !isLineConfigured(cfg, accountId),
  },
  credentials: [
    {
      inputKey: "token",
      providerHint: channel,
      credentialLabel: "渠道通行令牌",
      preferredEnvVar: "LINE_CHANNEL_ACCESS_TOKEN",
      helpTitle: "LINE Messaging API",
      helpLines: LINE_SETUP_HELP_LINES,
      envPrompt: "检测到LINE_CHANNEL_ACCESS_TOKEN. 使用环境变量吗?",
      keepPrompt: "LINE 渠道通行令牌已经配置.是否保持?",
      inputPrompt: "输入 LINE 渠道通行令牌",
      allowEnv: ({ accountId }) => accountId === DEFAULT_ACCOUNT_ID,
      inspect: ({ cfg, accountId }) => {
        const resolved = resolveLineAccount({ cfg, accountId });
        return {
          accountConfigured: Boolean(
            resolved.channelAccessToken.trim() && resolved.channelSecret.trim(),
          ),
          hasConfiguredValue: Boolean(
            resolved.config.channelAccessToken?.trim() || resolved.config.tokenFile?.trim(),
          ),
          resolvedValue: resolved.channelAccessToken.trim() || undefined,
          envValue:
            accountId === DEFAULT_ACCOUNT_ID
              ? process.env.LINE_CHANNEL_ACCESS_TOKEN?.trim() || undefined
              : undefined,
        };
      },
      applyUseEnv: ({ cfg, accountId }) =>
        patchLineAccountConfig({
          cfg,
          accountId,
          enabled: true,
          clearFields: ["channelAccessToken", "tokenFile"],
          patch: {},
        }),
      applySet: ({ cfg, accountId, resolvedValue }) =>
        patchLineAccountConfig({
          cfg,
          accountId,
          enabled: true,
          clearFields: ["tokenFile"],
          patch: { channelAccessToken: resolvedValue },
        }),
    },
    {
      inputKey: "password",
      providerHint: "line-secret",
      credentialLabel: "channel 密钥",
      preferredEnvVar: "LINE_CHANNEL_SECRET",
      helpTitle: "LINE Messaging API",
      helpLines: LINE_SETUP_HELP_LINES,
      envPrompt: "检测到LINE_CHANNEL_SECRET . 使用环境变量吗?",
      keepPrompt: "LINE 渠道密钥已经配置. 是否保持?",
      inputPrompt: "输入 LINE 渠道密钥",
      allowEnv: ({ accountId }) => accountId === DEFAULT_ACCOUNT_ID,
      inspect: ({ cfg, accountId }) => {
        const resolved = resolveLineAccount({ cfg, accountId });
        return {
          accountConfigured: Boolean(
            resolved.channelAccessToken.trim() && resolved.channelSecret.trim(),
          ),
          hasConfiguredValue: Boolean(
            resolved.config.channelSecret?.trim() || resolved.config.secretFile?.trim(),
          ),
          resolvedValue: resolved.channelSecret.trim() || undefined,
          envValue:
            accountId === DEFAULT_ACCOUNT_ID
              ? process.env.LINE_CHANNEL_SECRET?.trim() || undefined
              : undefined,
        };
      },
      applyUseEnv: ({ cfg, accountId }) =>
        patchLineAccountConfig({
          cfg,
          accountId,
          enabled: true,
          clearFields: ["channelSecret", "secretFile"],
          patch: {},
        }),
      applySet: ({ cfg, accountId, resolvedValue }) =>
        patchLineAccountConfig({
          cfg,
          accountId,
          enabled: true,
          clearFields: ["secretFile"],
          patch: { channelSecret: resolvedValue },
        }),
    },
  ],
  allowFrom: createAllowFromSection({
    helpTitle: "LINE 允许列表",
    helpLines: LINE_ALLOW_FROM_HELP_LINES,
    message: "LINE 允许项 (user id)",
    placeholder: "U1234567890abcdef1234567890abcdef",
    invalidWithoutCredentialNote:
      "LINE 允许项需要原始用户id，类似 U1234567890abcdef1234567890abcdef.",
    parseInputs: splitSetupEntries,
    parseId: parseLineAllowFromId,
    apply: ({ cfg, accountId, allowFrom }) =>
      patchLineAccountConfig({
        cfg,
        accountId,
        enabled: true,
        patch: { dmPolicy: "allowlist", allowFrom },
      }),
  }),
  dmPolicy: lineDmPolicy,
  completionNote: {
    title: "LINE webhook",
    lines: [
      "保存凭据后在 LINE 控制台中启用 Use webhook。",
      "默认 webhook URL: https://<gateway-host>/line/webhook",
      "如果设置了 channels.line.webhookPath，请更新 URL 以匹配。",
      `文档：${formatDocsLink("/channels/line", "channels/line")}`,
    ],
  },
  disable: (cfg) => setSetupChannelEnabled(cfg, channel, false),
};
