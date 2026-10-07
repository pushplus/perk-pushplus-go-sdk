package pushplus

import (
	"context"
	"strconv"
)

const (
	// SendTypeQQSelf 渠道配置发送类型：发给自己（需指定 BotAppID）。
	SendTypeQQSelf = 1
	// SendTypeQQGroup 渠道配置发送类型：发送到 QQ 群，未指定 SendType 时的默认值。
	SendTypeQQGroup = 2
)

// QQBotAPI 开放接口 - QQ 机器人（文档「十. QQ机器人接口」）。
//
// 除 pushplus 官方机器人外，用户还可以添加自有机器人；*ByBot 方法用于指定要操作的机器人，
// 不带 ByBot 的方法按官方/默认机器人处理。
type QQBotAPI struct {
	core *core
	akm  *AccessKeyManager
}

func newQQBotAPI(c *core, akm *AccessKeyManager) *QQBotAPI {
	return &QQBotAPI{core: c, akm: akm}
}

// GetBindLink 获取官方机器人的绑定链接与绑定码；refresh 为 true 时旧绑定码失效并重新生成。
func (a *QQBotAPI) GetBindLink(ctx context.Context, refresh bool) (*QQBotBindLink, error) {
	return a.GetBindLinkByBot(ctx, "", refresh)
}

// GetBindLinkByBot 获取指定机器人的绑定链接与绑定码；botAppID 为空时为官方机器人。
func (a *QQBotAPI) GetBindLinkByBot(ctx context.Context, botAppID string, refresh bool) (*QQBotBindLink, error) {
	var params []queryParam
	if refresh {
		params = append(params, queryParam{"refresh", "true"})
	}
	if botAppID != "" {
		params = append(params, queryParam{"botAppId", botAppID})
	}
	path := appendQuery("/api/open/qqBot/getBindLink", params)
	return executeOpen[*QQBotBindLink](ctx, a.core, a.akm, "GET", path, nil)
}

// BotInfo 查询默认机器人的绑定状态。
func (a *QQBotAPI) BotInfo(ctx context.Context) (*QQBotBindInfo, error) {
	return a.BotInfoByBot(ctx, "")
}

// BotInfoByBot 查询指定机器人的绑定状态；botAppID 为空时为默认机器人。
func (a *QQBotAPI) BotInfoByBot(ctx context.Context, botAppID string) (*QQBotBindInfo, error) {
	return executeOpen[*QQBotBindInfo](ctx, a.core, a.akm, "GET", withBotAppID("/api/open/qqBot/botInfo", botAppID), nil)
}

// Unbind 解绑官方 QQ 机器人。
func (a *QQBotAPI) Unbind(ctx context.Context) error {
	return a.UnbindByBot(ctx, "")
}

// UnbindByBot 解绑指定 QQ 机器人；botAppID 为空时解绑官方机器人。
func (a *QQBotAPI) UnbindByBot(ctx context.Context, botAppID string) error {
	_, err := executeOpen[any](ctx, a.core, a.akm, "GET", withBotAppID("/api/open/qqBot/unbind", botAppID), nil)
	return err
}

// GroupList 获取所有机器人已加入的 QQ 群列表。
func (a *QQBotAPI) GroupList(ctx context.Context) ([]QQGroupItem, error) {
	return a.GroupListByBot(ctx, "")
}

// GroupListByBot 获取指定机器人已加入的 QQ 群列表；botAppID 为空时返回全部。
func (a *QQBotAPI) GroupListByBot(ctx context.Context, botAppID string) ([]QQGroupItem, error) {
	return executeOpen[[]QQGroupItem](ctx, a.core, a.akm, "GET", withBotAppID("/api/open/qqBot/groupList", botAppID), nil)
}

// List 获取 QQ 机器人渠道配置列表。
func (a *QQBotAPI) List(ctx context.Context, query *PageQuery) (*PageResult[QQBotItem], error) {
	var body any = query
	if query == nil {
		body = struct{}{}
	}
	return executeOpen[*PageResult[QQBotItem]](ctx, a.core, a.akm, "POST", "/api/open/qqBot/list", body)
}

// Add 新增 QQ 机器人渠道配置：发到指定 QQ 群（SendType=2），或用指定机器人发给自己（SendType=1）。
func (a *QQBotAPI) Add(ctx context.Context, req *QQBotSaveRequest) error {
	_, err := executeOpen[any](ctx, a.core, a.akm, "POST", "/api/open/qqBot/add", withDefaultSendType(req))
	return err
}

// Edit 修改 QQ 机器人渠道配置；配置编码不可修改，但需传原值。
func (a *QQBotAPI) Edit(ctx context.Context, req *QQBotSaveRequest) error {
	_, err := executeOpen[any](ctx, a.core, a.akm, "POST", "/api/open/qqBot/edit", withDefaultSendType(req))
	return err
}

// Delete 删除 QQ 机器人渠道配置。
func (a *QQBotAPI) Delete(ctx context.Context, id int64) error {
	path := appendQuery("/api/open/qqBot/delete", []queryParam{{"id", strconv.FormatInt(id, 10)}})
	_, err := executeOpen[any](ctx, a.core, a.akm, "DELETE", path, nil)
	return err
}

// MyBots 我的 QQ 机器人列表：官方与自有机器人及其绑定状态、自有机器人接入信息。
func (a *QQBotAPI) MyBots(ctx context.Context) (*QQMyBotList, error) {
	return executeOpen[*QQMyBotList](ctx, a.core, a.akm, "GET", "/api/open/qqBot/myBots", nil)
}

// PreviewCustomBot 校验自有机器人凭证并获取头像昵称，不会保存。
func (a *QQBotAPI) PreviewCustomBot(ctx context.Context, req *QQCustomBotRequest) (*QQBotInfo, error) {
	return executeOpen[*QQBotInfo](ctx, a.core, a.akm, "POST", "/api/open/qqBot/customBot/preview", req)
}

// AddCustomBot 添加自有机器人。
func (a *QQBotAPI) AddCustomBot(ctx context.Context, req *QQCustomBotRequest) error {
	_, err := executeOpen[any](ctx, a.core, a.akm, "POST", "/api/open/qqBot/customBot/add", req)
	return err
}

// EditCustomBot 修改自有机器人的 AppSecret。
func (a *QQBotAPI) EditCustomBot(ctx context.Context, req *QQCustomBotRequest) error {
	_, err := executeOpen[any](ctx, a.core, a.akm, "POST", "/api/open/qqBot/customBot/edit", req)
	return err
}

// RefreshCustomBot 刷新自有机器人的头像昵称。
func (a *QQBotAPI) RefreshCustomBot(ctx context.Context, botAppID string) error {
	path := appendQuery("/api/open/qqBot/customBot/refresh", []queryParam{{"botAppId", botAppID}})
	_, err := executeOpen[any](ctx, a.core, a.akm, "GET", path, nil)
	return err
}

// DeleteCustomBot 删除自有机器人，同时删除该机器人上的绑定、QQ 群与渠道配置。
func (a *QQBotAPI) DeleteCustomBot(ctx context.Context, botAppID string) error {
	path := appendQuery("/api/open/qqBot/customBot/delete", []queryParam{{"botAppId", botAppID}})
	_, err := executeOpen[any](ctx, a.core, a.akm, "DELETE", path, nil)
	return err
}

// SetDefault 设置默认 QQ 机器人，需已绑定；发送时不填 Option 即用默认机器人发给自己。
func (a *QQBotAPI) SetDefault(ctx context.Context, botAppID string) error {
	path := appendQuery("/api/open/qqBot/setDefault", []queryParam{{"botAppId", botAppID}})
	_, err := executeOpen[any](ctx, a.core, a.akm, "GET", path, nil)
	return err
}

func withBotAppID(path, botAppID string) string {
	if botAppID == "" {
		return path
	}
	return appendQuery(path, []queryParam{{"botAppId", botAppID}})
}

// withDefaultSendType 复制一份请求并补上默认 sendType，避免修改调用方传入的结构体。
func withDefaultSendType(req *QQBotSaveRequest) *QQBotSaveRequest {
	if req == nil {
		return nil
	}
	copied := *req
	if copied.SendType == 0 {
		copied.SendType = SendTypeQQGroup
	}
	return &copied
}
