use std::borrow::Cow;

pub(super) fn issue(message: &str, chinese: bool) -> Cow<'_, str> {
    if !chinese {
        return message.into();
    }
    if let Some(status) = message
        .strip_prefix("Provider rejected the request (HTTP ")
        .and_then(|value| value.strip_suffix(')'))
        .and_then(|value| value.parse::<u16>().ok())
    {
        return format!("服务商拒绝了请求（HTTP {status}）").into();
    }
    match message {
        "Authentication failed" => "身份验证失败，请检查 API 密钥。",
        "Rate limit reached" => "已达到服务商请求频率限制。",
        "Network request failed" => "网络请求失败。",
        "Network response failed" => "读取网络响应失败。",
        "Could not initialize the HTTP client" => "无法初始化 HTTP 客户端。",
        "Provider redirect refused" => "服务商返回了重定向，请检查端点地址。",
        "Response is too large" => "服务商响应过大。",
        "Invalid JSON response" => "服务商返回的 JSON 无效。",
        "Invalid provider URL" => "请输入有效的 HTTP 或 HTTPS 端点。",
        "Provider returned an invalid model list" => "服务商返回的模型列表无效。",
        "Provider stream event is too large" => "服务商返回的流式事件过大。",
        "Provider interrupted the stream" | "Provider ended the stream before completion" => {
            "服务商提前结束了回复。"
        }
        "Invalid provider stream event" => "服务商返回的流式事件无效。",
        "Provider reported a stream error" => "服务商在生成回复时报告了错误。",
        "Reply is too large" => "回复过长。",
        "Too many tool calls in one round" => "本轮工具调用过多。",
        "Invalid tool call" | "Invalid Anthropic tool arguments" | "Missing tool block" => {
            "服务商返回的工具调用无效。"
        }
        "Reached the eight-round tool limit" => "已达到八轮工具调用上限。",
        "Provider returned an empty title" => "服务商未返回标题。",
        "Provider returned an empty summary" => "服务商未返回摘要。",
        "Summary exceeds 12 KiB" => "摘要超过 12 KiB。",
        "Choose an earlier reply to fit the context limit" => {
            "请选择更早的回复，让待摘要内容符合上下文上限。"
        }
        "Choose a reply after the current summary" => "请选择当前摘要范围之后的回复。",
        "Choose an assistant reply for the summary" => "请选择一条助手回复作为摘要范围的终点。",
        "Conversation changed while generating the summary" => "生成摘要时对话已发生变化。",
        "Conversation context exceeds the assistant context limit" => {
            "对话资料和摘要超过助手的上下文上限。"
        }
        "Enter a provider name" => "请输入服务商名称。",
        "Enter at least one model" => "请至少输入一个模型 ID。",
        "Enter an assistant name" => "请输入助手名称。",
        "Enter a conversation title" => "请输入对话标题。",
        "Enter a project name" => "请输入项目名称。",
        "Project no longer exists" => "项目已不存在。",
        "Project files must be UTF-8 text" => "项目资料须为 UTF-8 文本。",
        "Project context exceeds 48 KiB" => "项目资料超过 48 KiB。",
        "Enter the MCP executable" => "请输入 MCP 可执行程序。",
        "Invalid numeric field" | "Invalid sampling or token limit" => "请检查生成参数。",
        "Choose a model" => "请选择模型。",
        "Choose an available provider" | "The selected provider was deleted" => {
            "请选择可用的服务商。"
        }
        "Write a message or attach a file" => "请输入消息或添加附件。",
        "Attachment no longer exists" => "附件已不存在。",
        "Message no longer exists" => "消息已不存在。",
        "Conversation no longer exists" => "对话已不存在。",
        "Conversation path no longer exists" => "对话分支已不存在。",
        "Unsupported ChatQuay workspace file" => "此文件不是受支持的 ChatQuay 工作区。",
        "Workspace integrity check failed" => "工作区完整性检查失败。",
        "A file already exists at the destination" => "目标位置已有文件。",
        "Could not save the workspace file" => "无法保存工作区文件。",
        "Could not open workspace" => "无法打开工作区。",
        "Could not open attachment" => "无法打开附件。",
        "Attachment exceeds 16 MiB" => "单个附件不能超过 16 MiB。",
        "Unsupported attachment format"
        | "The attachment must be UTF-8 text or a supported image"
        | "Unsupported clipboard image format" => "请选择 UTF-8 文档或受支持的图片。",
        "Could not read the system credential" => "无法读取系统凭据。",
        "Could not update the system credential" => "无法更新系统凭据。",
        "Could not start the configured MCP server" => "无法启动配置的 MCP 服务。",
        "Unsupported MCP version" => "不支持此 MCP 协议版本。",
        "MCP request timed out" => "MCP 请求超时。",
        "MCP server rejected the request" => "MCP 服务拒绝了请求。",
        _ => message,
    }
    .into()
}
