# 记录面聊与声纹：跨端接口契约

版本：2026-12-24（草案 v0.1）。依据：《记录面聊》PRD V0.9、《声纹识别与管理》PRD V0.4、《记录面聊 后端开发计划》。
字段以 `facechat/facechat.proto` 和 `constant/constant.go` 为准。本文只定跨端、跨仓库的接口，各端内部实现自定。

开发分支统一为 `feat/face-chat`（protocol、im-server、im-sdk-core、im-document-all、im-voice）。契约有变化时更新本文并在文末变更记录里写明。

## 0. 角色和组件

|名称|说明|
|---|---|
|im-voice|新的语音服务：面聊业务、录音接入、转写、区分发言人、声纹、会后处理。客户端的面聊和声纹接口都由它提供|
|im-server|IM 服务。面聊会话是一个「面聊群」，发言、卡片、提示都是群消息|
|客户端|PC、Android、iOS。只有面聊创建人的设备采集录音，其他成员只看|

## 1. 常量

|类型|编号|名称|消息体|
|---|---|---|---|
|群类型|3|`FaceChatGroup`|群资料 `ex` 里的 `faceChat` 为 `FaceChatGroupEx`（§3）|
|消息|216|`FaceChatUtterance` 一句发言|`FaceChatUtteranceElem`|
|消息|217|`FaceChatInviteCard` 邀请卡片|`FaceChatInviteCardElem`|
|消息|218|`FaceChatResultCard` 结果卡|`FaceChatResultCardElem`|
|消息|219|`FaceChatTip` 系统提示|`FaceChatTipElem`|
|通知|2123|`FaceChatCandidateNotification` 候选发言人变化|`FaceChatCandidateTips`|
|通知|2124|`VoiceprintChangedNotification` 声纹状态变更|`VoiceprintChangedTips`|

消息 `content`、通知（2123、2124）的内容和群资料 `ex` 里的 `faceChat`，都是对应结构的 protojson 编码（Go 端用 `facechat.MarshalContent` / `UnmarshalContent`）：

- 字段名小驼峰，零值也输出；
- 枚举输出字符串名（如 `"SPEAKER_KIND_NUMBERED"`）；
- **64 位整数（int64，如 `startMs`、`startTime`、`durationMs`）输出为字符串**，如 `"startMs":"125300"`。客户端解析时要同时接受字符串和数字；
- 客户端对未知枚举值、未知字段要容忍。`schemaVersion` 当前为 1。

HTTP 接口（§5）的响应是普通 JSON，数字就是数字，不受上面这条影响。

## 2. 消息

### 2.1 216 发言

由面聊创建人账号发出，`sendID` 是创建人，但**发言人以 `speaker` 为准**，不能按 `sendID` 显示头像和姓名。

```json
{
  "schemaVersion": 1,
  "roundID": "r_01J...", "roundIndex": 1,
  "utteranceID": "u_01J...",
  "startMs": "125300", "endMs": "129800", "startTime": "1798090000000",
  "text": "周五上线有点紧，开发还差两个接口。",
  "final": true, "formal": false, "overlap": false,
  "speaker": { "kind": "SPEAKER_KIND_NUMBERED", "number": 2, "userID": "", "name": "", "source": "SPEAKER_SOURCE_AUTO" }
}
```

**更新方式**：同一条消息通过编辑消息（2117）原地更新，客户端用现有的编辑回调刷新气泡。

|场景|变化|
|---|---|
|流式中间片|`text` 增长，`final=false`；只推在线端（Transient），不落库，拉历史时看不到中间态|
|一句定稿|`final=true`|
|发言人变化|`speaker` 变化（自动整理编号、创建人确认、手动改名）|
|会后正式文字|`formal=true`，`text` 换成正式文字|

**发言人显示**：

|kind|显示|
|---|---|
|`SPEAKER_KIND_NUMBERED`|「发言人{number}」，占位头像|
|`SPEAKER_KIND_UNIDENTIFIED`|「未识别发言人」，占位头像。相同标签不表示同一个人|
|`SPEAKER_KIND_USER`|按 `userID` 显示用户头像和最新姓名（`name` 为署名时的快照，取不到资料时用它）|
|`SPEAKER_KIND_CUSTOM`|显示 `name`（如「客户张总」），占位头像|

**其他规则**：
- 按 `startTime` 排序展示；同一 `utteranceID` 只显示一条。
- 发言消息**不推送离线通知**、**不计未读**（服务端发送时关闭）。会话列表最后一条消息可以显示发言内容。
- 创建人点击发言人名称可以纠错（§5.1 `PATCH /facechat/utterances/{id}/speaker`）。其他成员不能改。

### 2.2 217 邀请卡片

由邀请人发到和受邀人的单聊。不含任何发言或总结内容。

```json
{ "schemaVersion": 1, "inviteID": "i_01J...", "groupID": "fc_123", "inviterUserID": "u1",
  "faceChatName": "12月22日 11:33 面聊", "roundCount": 2, "source": "INVITE_SOURCE_MANUAL" }
```

- 卡片文案：「{inviter}邀请你加入面聊」、面聊名称、「接受后可查看本会话全部历史及后续记录和总结」、「包含此前 {roundCount} 场面聊」（roundCount > 0 时）。
- **卡片状态不在消息里**，打开或渲染时调 `GET /facechat/invites/{inviteID}`：

|status|卡片显示|
|---|---|
|`pending`|「接受邀请并查看」「暂不加入」|
|`accepted`|「查看面聊」，点击进入会话|
|`revoked`|「你已不在这次面聊中」，不能进入|
|`invalid`|「邀请已失效」（面聊已删除等）|

- 「暂不加入」只关闭卡片，不调接口，之后还能再打开接受。
- 发给邀请人自己的那一侧（单聊里自己发出的卡片），显示「已邀请{invitee}加入面聊」，不显示按钮。

### 2.3 218 结果卡

每场结束后由创建人账号在群里发出，处理进度变化时编辑更新（落库）。

```json
{ "schemaVersion": 1, "roundID": "r_01J...", "roundIndex": 1,
  "startTime": "1798090000000", "endTime": "1798091800000", "durationMs": "1712000",
  "stage": "POST_STAGE_DONE", "status": "POST_STATUS_OK", "todoCount": 3, "summaryStale": false,
  "docs": { "saved": false, "summaryDocID": "", "todoDocID": "", "summaryDocURL": "", "todoDocURL": "", "hasUpdate": false } }
```

|stage / status|卡片显示|操作|
|---|---|---|
|`RETRANSCRIBING` / `RUNNING`|「正在整理面聊记录」|—|
|`SUMMARIZING` / `RUNNING`|「正在生成面聊总结和待办清单…」|—|
|`DONE` / `OK`|《面聊总结》《待办清单》两个入口，待办条数|打开文档：`GET /facechat/rounds/{rid}/summary`；保存：§5.1|
|`DONE` / `INSUFFICIENT`|「本次面聊没有足够的有效内容生成总结。」|—|
|`DONE` / `RETRANSCRIBE_FAILED`|「面聊记录整理失败，实时文字已保留」|创建人：「重新处理」`POST .../reprocess`|
|`DONE` / `SUMMARY_FAILED`|「总结生成失败，发言记录已保留。」|创建人：「重新生成」`POST .../summary/regenerate`|

- `summaryStale=true`：显示「发言人已修改，可重新生成总结」，创建人有「重新生成」按钮。
- `docs.saved=false`：已加入的成员显示「保存到云文档」；`true`：显示「查看云文档」，打开 `summaryDocURL` / `todoDocURL`。
- `docs.hasUpdate=true`：创建人显示「有更新」和「更新云文档」（`POST .../docs/update`）。

### 2.4 219 系统提示

灰色居中显示，不计未读，不参与总结。

|kind|文案（按查看人视角）|
|---|---|
|`TIP_KIND_STARTED`|创建人：「你开始了记录面聊。智能助手将根据发言生成总结和待办事项。」其他人：「{operator}开始了记录面聊。」第 1 场下方显示「邀请面聊成员」（仅创建人）|
|`TIP_KIND_ENDED`|「面聊已结束」|
|`TIP_KIND_RENAMED`|`auto=true`：「根据面聊记录，修改面聊名称为“{name}”」；否则「{operator}修改面聊名称为“{name}”」|
|`TIP_KIND_INVITE_SENT`|邀请人：「你已向{targets}发出面聊邀请」；其他人：「{operator}向{targets}发出了面聊邀请」|
|`TIP_KIND_INTERRUPTED`|「录音已中断（{fromMs}～{toMs}）」|

### 2.5 面聊群里的现有通知

|通知|面聊群里的处理|
|---|---|
|1509 成员被邀请（接受邀请后由服务端以邀请人身份发出）|按视角显示：邀请人「你邀请{x}加入了面聊」；被邀请人「{inviter}邀请你加入了面聊」；其他人「{inviter}邀请{x}加入了面聊」|
|1508 成员被移出|被移出的人：关闭会话、清理本地数据（§6）；其他人：「{x}已被移出面聊」|
|1501 建群、1502 群资料变更、1520 改名|**不显示灰色提示**（建群提示由 219 STARTED 代替；录音状态变化会频繁更新群资料；改名提示以 219 为准）|
|1511 群解散（删除面聊）|关闭会话，清理本地数据（§6）|

## 3. 面聊群和录音状态

面聊群 `groupType = 3`。群资料 `ex` 为 JSON，其中 `faceChat` 字段：

```json
{ "faceChat": { "schemaVersion": 1, "creatorUserID": "u1", "state": "RECORDING_STATE_RECORDING",
  "activeRoundID": "r_01J...", "activeRoundIndex": 2, "roundCount": 2,
  "accumulatedMs": "600000", "resumedAt": "1798090600000" } }
```

- **录音时长** = `accumulatedMs` + （`state` 为 RECORDING 时）`当前时间 - resumedAt`。客户端自行计时显示。
- **会话列表**：`state` 为 RECORDING / PAUSED / INTERRUPTED 时，显示录音状态图标。
- **会话底部**：创建人显示录音控制（§4，`state` 以录音连接上的 `state` 帧为准）；其他成员只显示状态文字「面聊中」「已暂停」「录音已中断」。
- **头部**：「创建人：{creator}」。
- **入口限制**：面聊群不显示普通群的邀请、群二维码、群公告、转让群主等入口；成员入口只对创建人显示「邀请」「移除」。

## 4. 录音连接（只有创建人）

```
wss://{IM_VOICE_HOST}/facechat/rounds/{roundID}/audio?token={IM 令牌}&operationID={id}
```

**上行**：

|帧|内容|
|---|---|
|二进制|PCM 16kHz、16 位小端、单声道。每帧 100ms（3200 字节），按采集节奏发送，不要攒包|
|文本|`{"type":"pause"}`、`{"type":"resume"}`、`{"type":"end"}`、`{"type":"ping"}`|

**下行**（文本，JSON）：

|type|内容|
|---|---|
|`state`|`{"type":"state","state":"RECORDING_STATE_RECORDING","durationMs":600000,"level":0.42}`，每 200ms 一次；`level` 为 0～1 的音量，用于显示音量变化|
|`warn`|`{"type":"warn","code":"transcribe_delayed","msg":"转写延迟，仍在录音"}`；恢复后 `{"type":"warn","code":"transcribe_recovered"}`|
|`error`|`{"type":"error","code":26xxx,"msg":"..."}`，随后服务端关闭连接|
|`pong`|回应 ping|

**规则**：
- 连接建立后服务端回第一个 `state` 帧，客户端这时才显示「面聊中」和计时（PRD §3.1）。
- 暂停时客户端**同时停止采集**，不要继续上传。
- 断线后 10 秒内用同一地址重连即可续录；超过 10 秒，服务端把这一场标为「录音已中断」并写 219 提示，重连后自动恢复。
- 同一场只允许一条连接；新连接建立后，旧连接会收到 `error`（`26010`）并被关闭。

## 5. HTTP 接口

- **地址**：`https://{IM_VOICE_HOST}`。
- **请求头**：`token`（IM 令牌）、`operationID`（每次请求唯一）。
- **方法和格式**：请求、响应都是 JSON。
- **响应**：外层和 im-server 一致：`{"errCode":0,"errMsg":"","errDlt":"","data":{...}}`。`errCode` 非 0 表示失败，错误码见 §5.4。

### 5.1 面聊

|接口|请求|响应 data|说明|
|---|---|---|---|
|`GET /facechat/guide`|—|`{"needGuide":true}`|没使用过面聊、且没有有效声纹时为 true。用于首次发起页和首次接受邀请后显示「录入声纹」|
|`POST /facechat`|`{"idempotencyKey":"客户端生成"}`|`{"groupID","conversationID","roundID","roundIndex":1,"audioURL"}`|新建面聊和第 1 场。同一 `idempotencyKey` 重复调用返回同一结果。拿到后连接 `audioURL`；**采集成功（收到第一个 state 帧）才算使用过面聊**|
|`POST /facechat/{groupID}/rounds`|`{"idempotencyKey"}`|`{"roundID","roundIndex","audioURL"}`|继续面聊（只有创建人；当前没有进行中的场次）|
|`POST /facechat/rounds/{roundID}/pause`、`/resume`、`/end`|—|`{"state"}`|和录音连接上的控制帧等效，连接断开时也能结束|
|`GET /facechat/{groupID}`|—|`{"groupID","name","creatorUserID","roundCount","state","rounds":[{"roundID","roundIndex","startTime","endTime","durationMs","stage","status"}]}`|面聊详情|
|`PUT /facechat/{groupID}/name`|`{"name"}`|—|改名（只有创建人；1～30 个字）|
|`DELETE /facechat/{groupID}`|—|—|删除面聊（只有创建人；进行中不能删，返回 26004）|
|`GET /facechat/{groupID}/members`|—|`{"members":[{"userID","joinTime"}],"pending":[{"userID","inviteID","invitedAt"}]}`|成员和待接受的人|
|`POST /facechat/{groupID}/invites`|`{"userIDs":["u2","u3"]}`|`{"results":[{"userID","inviteID","ok":true,"errCode":0}]}`|手动邀请（只有创建人）。已加入或已有待接受邀请的人返回 26006，失败只影响该人|
|`GET /facechat/invites/{inviteID}`|—|`{"status":"pending\|accepted\|revoked\|invalid","groupID","faceChatName","roundCount"}`|只有受邀人和邀请人可以查|
|`POST /facechat/invites/{inviteID}/accept`|—|`{"groupID","conversationID","needGuide":false}`|接受邀请。已加入时直接成功（不重复计数）。`needGuide=true` 时显示「录入声纹并查看」「直接查看」|
|`DELETE /facechat/{groupID}/members/{userID}`|—|—|移除成员（只有创建人）|
|`PATCH /facechat/utterances/{utteranceID}/speaker`|`{"userID":"u2"}` 或 `{"name":"客户张总"}`，加 `"scope":"one\|label"`|`{"updated":12}`|人工纠错（只有创建人）。`label` 改本场同一编号的全部发言（「未识别发言人」只能用 `one`）。不发邀请、不改权限|
|`GET /facechat/rounds/{roundID}/candidates`|—|`{"candidates":[{"candidateID","label":{"kind","number"},"userID","name","isMember":false,"hasPendingInvite":false,"utteranceIDs":["..."]}]}`|候选发言人（只有创建人）。已失效的不返回|
|`POST /facechat/candidates/{candidateID}/confirm`|—|`{"updated":12,"inviteID":"i_..."}`|确认。对方不是成员且没有待接受邀请时同时发邀请（`inviteID` 非空）。候选已失效返回 26008|
|`POST /facechat/candidates/{candidateID}/reject`|—|—|不是|
|`GET /facechat/rounds/{roundID}/summary`|—|见 §5.3|总结和待办（成员可查）|
|`POST /facechat/rounds/{roundID}/reprocess`|—|—|重新处理（只有创建人；仅 `RETRANSCRIBE_FAILED`）|
|`POST /facechat/rounds/{roundID}/summary/regenerate`|—|—|重新生成（只有创建人）|
|`POST /facechat/rounds/{roundID}/docs`|—|`{"summary":{"ok":true,"docID","url"},"todo":{"ok":false,"errCode":26012}}`|保存到云文档（已加入的成员）。已保存的直接返回；只成功一份时再调只补齐失败的|
|`POST /facechat/rounds/{roundID}/docs/update`|`{"confirmOverwrite":false}`|`{"manualEdited":true}`|按最新总结更新云文档（只有创建人）。文档有人工修改且 `confirmOverwrite=false` 时不更新，返回 `manualEdited=true`，客户端提示「文档已有人工修改，更新后可在历史版本中找回」后带 `true` 再调|
|`GET /facechat/{groupID}/search?q=&speakerUserID=&speakerName=&cursor=`|—|`{"items":[{"type":"utterance\|summary\|todo","roundID","roundIndex","utteranceID","seq","snippet"}],"nextCursor"}`|查找面聊内容|

### 5.2 声纹（只能操作本人）

|接口|请求|响应 data|说明|
|---|---|---|---|
|`GET /voiceprint`|—|`VoiceprintState`（§7）|读取失败返回错误码，客户端显示「暂时无法获取，重试」，**不能当成未录入**|
|`POST /voiceprint/enroll`|`multipart/form-data`：`audio`（WAV，16kHz、16 位、单声道，5～15 秒，≤ 1MB），`source`（`profile` 或 `face_chat_guide`），`consentVersion`|`VoiceprintState`|主动录入或重新录入。不合格返回 26020～26023，原声纹不变|
|`PUT /voiceprint/consent`|`{"meetingAutoEnroll":true}` 或 `{"recognitionScope":"RECOGNITION_SCOPE_JOINED_OR_INVITED"}`，加 `consentVersion`|`VoiceprintState`|两项授权分别修改，一次只改一项。结果未知时（超时等）重新 `GET /voiceprint`|
|`DELETE /voiceprint`|—|`VoiceprintState`（`status=DELETING`）|删除，同时关闭两项授权。完成后通过 2124 通知|

`consentVersion` 是客户端展示的授权说明文案的版本号（由产品定稿后给出），服务端用于留存授权记录。

### 5.3 总结和待办

```json
{
  "roundID": "r_01J...", "version": 2,
  "header": { "faceChatName": "精准新增暂停统一策略", "roundIndex": 1, "creatorUserID": "u1",
              "startTime": 1798090000000, "durationMs": 1712000 },
  "title": "精准新增暂停统一策略",
  "sections": [
    { "topic": "项目交付时间讨论", "background": "...", "discussion": "...", "disagreements": "...",
      "decided":   [ { "text": "本周五先交付技术方案。", "sourceIDs": ["u_01", "u_05"] } ],
      "undecided": [ { "text": "周五能否同时完成开发，尚未确定。", "sourceIDs": ["u_02"] } ],
      "risks":     [ { "text": "第三方支付回调尚未确认。", "sourceIDs": ["u_07"] } ] }
  ],
  "todos": [
    { "action": "提交技术方案", "owner": { "kind": "SPEAKER_KIND_NUMBERED", "number": 2, "pending": true },
      "due": "周五", "sourceIDs": ["u_05"] },
    { "action": "跟进测试环境", "owner": { "kind": "SPEAKER_KIND_UNSPECIFIED", "pending": true },
      "due": "", "sourceIDs": ["u_06"] }
  ],
  "sources": { "u_01": { "seq": 1024, "clientMsgID": "..." } },
  "summaryMarkdown": "...", "todoMarkdown": "..."
}
```

- 空的栏目不输出（PRD §7.1「没有相关内容就省略该栏目」）。`todos` 为空时显示「本场未提取到明确待办」。
- **负责人**：`owner.pending=true` 时显示「（待确认）」；`kind` 为 UNSPECIFIED 时显示「待确认」。
- **截止时间**：`due` 为空时显示「未明确」。
- **查看原文**：按 `sources[id].seq` 定位会话里的消息并高亮。

### 5.4 错误码

|errCode|含义|
|---|---|
|26001|面聊不存在或已删除|
|26002|没有权限（不是创建人、不是成员）|
|26003|已有进行中的场次|
|26004|面聊进行中，不能删除|
|26005|当前用户已有一场正在录音（每人同时只能录一场）|
|26006|对方已加入或已有待接受的邀请|
|26007|邀请已失效或你已被移出|
|26008|候选已失效（授权变化、已处理）|
|26009|场次状态不允许该操作（如未结束时重新处理）|
|26010|录音连接被新的连接替代|
|26011|服务繁忙（全局录音场次已满），请稍后再试|
|26012|云文档保存失败|
|26013|云文档有人工修改，需确认覆盖|
|26020|录入：有效人声太短|
|26021|录入：声音太小或噪声过大|
|26022|录入：检测到多人声音|
|26023|录入：音频格式不符合要求|
|26024|声纹正在删除中|
|26030|声纹服务暂不可用（区别于未录入、未匹配）|
|26031|授权状态无法确认，请重试|

## 6. SDK 和客户端的本地处理

- **解析**：im-sdk-core 解析 216～219 和 2123、2124，通过回调交给界面。216 和 218 的编辑复用现有的编辑消息回调。
- **移出和删除**：本人被移出面聊群（1508），或面聊被删除、群解散（1511）时，SDK 清理本地该会话的消息、草稿和缓存，界面关闭会话（PRD AC-FC08）。
- **2123**：只有创建人会收到。界面据 `openCount` 显示或隐藏「识别到…可能是发言人」顶部提示，具体内容调候选接口获取。
- **2124**：刷新「我的声纹」和面聊详情里的声纹状态。

## 7. VoiceprintState

```json
{ "status": "VOICEPRINT_STATUS_ACTIVE", "version": 5, "meetingAutoEnroll": false,
  "recognitionScope": "RECOGNITION_SCOPE_NONE", "updatedAt": 1798090000000 }
```

|字段|显示|
|---|---|
|`status`|NONE：「未录入」；ACTIVE：「已录入」（`recognitionScope=NONE` 时另提示「尚未允许面聊使用声纹」）；DELETING：「删除中」|
|`meetingAutoEnroll`|「允许会议自动录入和优化声纹」开关。开启后状态仍为 NONE 时，提示「等待会议中有效的本人发言，也可现在录入」|
|`recognitionScope`|「不允许识别」「仅已加入或受邀的面聊」「同时允许符合条件的同事在未邀请我时识别」|

## 8. 待定

- 授权说明文案和 `consentVersion` 的取值（产品、合规）。
- `IM_VOICE_HOST` 的正式域名和路径前缀（运维配置 ALB 后确定）。
- 会议自动录入是否需要客户端入会时上报设备类型（会议室终端、个人设备），确认后补充到本文。

## 变更记录

|日期|内容|
|---|---|
|2026-12-24|v0.1 初稿|
