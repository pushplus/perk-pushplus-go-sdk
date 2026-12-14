package pushplus

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const accessKeyResponse = `{"code":200,"msg":"ok","data":{"accessKey":"AK-1","expiresIn":7200}}`

func TestOpenMessageList(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/message/list", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"pageSize":20,"total":1,"pages":1,"list":[{"title":"t1","shortCode":"SC1","channel":"wechat","messageType":0}]}}`)
	client := newTestClient(mock)

	page, err := client.OpenMessage().List(context.Background(), NewPageQuery(1, 20))
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	if page.Total != 1 || len(page.List) != 1 || page.List[0].ShortCode != "SC1" {
		t.Fatalf("分页结果解析错误: %+v", page)
	}
	if page.List[0].Channel != ChannelWechat {
		t.Fatalf("channel 解析错误: %v", page.List[0].Channel)
	}
}

func TestOpenMessageQueryResult(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("sendMessageResult", 200,
		`{"code":200,"msg":"ok","data":{"status":2,"errorMessage":"","updateTime":"2026-07-04 10:00:00"}}`)
	client := newTestClient(mock)

	result, err := client.OpenMessage().QueryResult(context.Background(), "SC1")
	if err != nil {
		t.Fatalf("QueryResult 失败: %v", err)
	}
	if result.StatusEnum() != SendStatusSuccess {
		t.Fatalf("期望发送成功状态，实际 %v", result.StatusEnum())
	}

	reqs := mock.requestsTo("sendMessageResult")
	if !strings.Contains(reqs[0].URL, "shortCode=SC1") {
		t.Fatalf("URL 缺少 shortCode 参数: %s", reqs[0].URL)
	}
}

func TestTopicListParamsSerialization(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/topic/list", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"pageSize":20,"total":0,"pages":0,"list":[]}}`)
	client := newTestClient(mock)

	_, err := client.Topic().List(context.Background(), NewTopicListQuery(1, 20, 0))
	if err != nil {
		t.Fatalf("Topic List 失败: %v", err)
	}

	reqs := mock.requestsTo("/api/open/topic/list")
	var body map[string]any
	if err := json.Unmarshal([]byte(reqs[0].Body), &body); err != nil {
		t.Fatalf("请求体不是合法 JSON: %v", err)
	}
	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("params 字段缺失: %s", reqs[0].Body)
	}
	if params["topicType"] != float64(0) {
		t.Fatalf("topicType 序列化错误: %v", params["topicType"])
	}
}

func TestBusinessFailureWithStringData(t *testing.T) {
	// 业务失败时 data 可能是字符串（如"群组不存在"），不应触发 JSON 类型不匹配。
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/topic/detail", 200,
		`{"code":600,"msg":"数据处理异常","data":"群组不存在"}`)
	client := newTestClient(mock)

	_, err := client.Topic().Detail(context.Background(), 999)
	if err == nil {
		t.Fatal("期望业务失败返回错误")
	}
	e, _ := AsError(err)
	if e.Code != 600 {
		t.Fatalf("期望 code=600，实际 %d", e.Code)
	}
	if !strings.Contains(e.Msg, "群组不存在") {
		t.Fatalf("data 中的错误描述应追加到 msg: %s", e.Msg)
	}
}

func TestOpenMessageDetailURL(t *testing.T) {
	client := newTestClient(newMockHTTPRequester(), WithBaseURL("https://www.pushplus.plus/"))
	url := client.OpenMessage().DetailURL("SC9")
	if url != "https://www.pushplus.plus/shortMessage/SC9" {
		t.Fatalf("DetailURL 拼接错误: %s", url)
	}
}

func TestClawBotQrcodeStatusParamName(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	client := newTestClient(mock)

	if err := client.ClawBot().GetQrcodeStatus(context.Background(), "QR1"); err != nil {
		t.Fatalf("GetQrcodeStatus 失败: %v", err)
	}
	reqs := mock.requestsTo("getQrcodeStatus")
	if !strings.HasSuffix(reqs[0].URL, "/api/open/clawBot/getQrcodeStatus?qrcode=QR1") {
		t.Fatalf("query 参数名应为 qrcode: %s", reqs[0].URL)
	}
}

func TestCmccBindAndStatus(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/cmcc/bind", 200, `{"code":200,"msg":"绑定成功"}`)
	mock.enqueue("/api/open/cmcc/info", 200,
		`{"code":200,"msg":"ok","data":{"bound":1,"apiKeyMasked":"ak_***xxx","createTime":"2026-09-14 10:20:00"}}`)
	mock.enqueue("/api/open/cmcc/test", 200, `{"code":200,"msg":"测试消息已发送"}`)
	mock.enqueue("/api/open/cmcc/unbind", 200, `{"code":200,"msg":"执行成功"}`)
	client := newTestClient(mock)
	ctx := context.Background()

	if err := client.Cmcc().Bind(ctx, "ak_xxxxxxxxxxxxxxxx"); err != nil {
		t.Fatalf("Bind 失败: %v", err)
	}
	var bindBody map[string]any
	if err := json.Unmarshal([]byte(mock.requestsTo("/api/open/cmcc/bind")[0].Body), &bindBody); err != nil {
		t.Fatalf("解析绑定请求体失败: %v", err)
	}
	if bindBody["apiKey"] != "ak_xxxxxxxxxxxxxxxx" {
		t.Fatalf("绑定请求体缺少 apiKey: %v", bindBody)
	}

	info, err := client.Cmcc().Info(ctx)
	if err != nil {
		t.Fatalf("Info 失败: %v", err)
	}
	if info.Bound != 1 || info.APIKeyMasked != "ak_***xxx" {
		t.Fatalf("绑定状态解析错误: %+v", info)
	}

	if err := client.Cmcc().SendTest(ctx); err != nil {
		t.Fatalf("SendTest 失败: %v", err)
	}
	if err := client.Cmcc().Unbind(ctx); err != nil {
		t.Fatalf("Unbind 失败: %v", err)
	}
}

func TestQQBotBindAndGroupConfig(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/qqBot/getBindLink", 200,
		`{"code":200,"msg":"ok","data":{"url":"https://qun.qq.com/qunpro/robot/share?robot_appid=1","bindCode":"A1B2C3","expireSeconds":300,"botName":"pushplus"}}`)
	mock.enqueue("/api/open/qqBot/botInfo", 200,
		`{"code":200,"msg":"ok","data":{"isBind":1,"receiveStatus":1,"createTime":"2026-08-26 10:00:00","botInfo":{"botAppId":"1","username":"pushplus"}}}`)
	mock.enqueue("/api/open/qqBot/groupList", 200,
		`{"code":200,"msg":"ok","data":[{"id":9,"groupOpenId":"OPEN-1","status":1,"groupName":"运维告警群","groupTags":["运维"],"groupMemberNum":128}]}`)
	mock.enqueue("/api/open/qqBot/list", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"pageSize":20,"total":1,"pages":1,"list":[{"id":3,"qqName":"运维告警群","qqCode":"ops-group","sendType":2,"qqGroupId":9}]}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	link, err := client.QQBot().GetBindLink(ctx, true)
	if err != nil {
		t.Fatalf("GetBindLink 失败: %v", err)
	}
	if link.BindCode != "A1B2C3" || link.ExpireSeconds != 300 {
		t.Fatalf("绑定链接解析错误: %+v", link)
	}
	if !strings.Contains(mock.requestsTo("getBindLink")[0].URL, "refresh=true") {
		t.Fatalf("refresh 参数未传递: %s", mock.requestsTo("getBindLink")[0].URL)
	}

	bind, err := client.QQBot().BotInfo(ctx)
	if err != nil {
		t.Fatalf("BotInfo 失败: %v", err)
	}
	if bind.IsBind != 1 || bind.BotInfo == nil || bind.BotInfo.Username != "pushplus" {
		t.Fatalf("绑定状态解析错误: %+v", bind)
	}

	groups, err := client.QQBot().GroupList(ctx)
	if err != nil {
		t.Fatalf("GroupList 失败: %v", err)
	}
	if len(groups) != 1 || groups[0].ID != 9 || len(groups[0].GroupTags) != 1 {
		t.Fatalf("QQ 群列表解析错误: %+v", groups)
	}

	if err := client.QQBot().Add(ctx, &QQBotSaveRequest{QQName: "运维告警群", QQCode: "ops-group", QQGroupID: 9}); err != nil {
		t.Fatalf("Add 失败: %v", err)
	}
	var addBody map[string]any
	if err := json.Unmarshal([]byte(mock.requestsTo("/api/open/qqBot/add")[0].Body), &addBody); err != nil {
		t.Fatalf("解析新增请求体失败: %v", err)
	}
	if addBody["sendType"] != float64(SendTypeQQGroup) || addBody["qqGroupId"] != float64(9) {
		t.Fatalf("新增请求体缺少默认 sendType 或群编号: %v", addBody)
	}

	page, err := client.QQBot().List(ctx, NewPageQuery(1, 20))
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	if len(page.List) != 1 || page.List[0].QQCode != "ops-group" {
		t.Fatalf("配置列表解析错误: %+v", page)
	}

	if err := client.QQBot().Delete(ctx, 3); err != nil {
		t.Fatalf("Delete 失败: %v", err)
	}
	del := mock.requestsTo("/api/open/qqBot/delete")[0]
	if del.Method != "DELETE" || !strings.Contains(del.URL, "id=3") {
		t.Fatalf("删除请求不正确: %s %s", del.Method, del.URL)
	}
}

func TestQQBotCustomBot(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/qqBot/myBots", 200,
		`{"code":200,"msg":"ok","data":{"bots":[{"botAppId":"1","botType":1,"isBind":1,"isDefault":1},{"botAppId":"102","botType":2}],"customBotCount":1,"customBotLimit":5,"webhookUrl":"https://www.pushplus.plus/api/common/qq/webhook"}}`)
	mock.enqueue("/api/open/qqBot/customBot/preview", 200,
		`{"code":200,"msg":"ok","data":{"botAppId":"102","username":"my-bot","botType":2}}`)
	mock.enqueue("/api/open/qqBot/getBindLink", 200,
		`{"code":200,"msg":"ok","data":{"bindCode":"A1B2C3","botAppId":"102","botType":2}}`)
	client := newTestClient(mock)
	ctx := context.Background()
	qq := client.QQBot()

	mine, err := qq.MyBots(ctx)
	if err != nil {
		t.Fatalf("MyBots 失败: %v", err)
	}
	if len(mine.Bots) != 2 || mine.Bots[1].BotType != 2 || mine.Bots[1].BotAppID != "102" || mine.CustomBotLimit != 5 {
		t.Fatalf("机器人列表解析错误: %+v", mine)
	}

	credential := &QQCustomBotRequest{BotAppID: "102", AppSecret: "secret"}
	preview, err := qq.PreviewCustomBot(ctx, credential)
	if err != nil || preview.Username != "my-bot" || preview.BotAppID != "102" {
		t.Fatalf("PreviewCustomBot 失败: %v %+v", err, preview)
	}
	if err := qq.AddCustomBot(ctx, credential); err != nil {
		t.Fatalf("AddCustomBot 失败: %v", err)
	}
	if !strings.Contains(mock.requestsTo("/api/open/qqBot/customBot/add")[0].Body, `"botAppId":"102","appSecret":"secret"`) {
		t.Fatalf("添加自有机器人请求体不正确")
	}

	link, err := qq.GetBindLinkByBot(ctx, "102", false)
	if err != nil || link.BotType != 2 {
		t.Fatalf("GetBindLinkByBot 失败: %v %+v", err, link)
	}
	linkURL := mock.requestsTo("getBindLink")[0].URL
	if !strings.Contains(linkURL, "botAppId=102") || strings.Contains(linkURL, "refresh") {
		t.Fatalf("绑定链接参数不正确: %s", linkURL)
	}

	if _, err := qq.GroupListByBot(ctx, "102"); err != nil {
		t.Fatalf("GroupListByBot 失败: %v", err)
	}
	if !strings.Contains(mock.requestsTo("groupList")[0].URL, "botAppId=102") {
		t.Fatalf("群列表未传 botAppId")
	}

	if err := qq.SetDefault(ctx, "102"); err != nil {
		t.Fatalf("SetDefault 失败: %v", err)
	}
	if !strings.Contains(mock.requestsTo("setDefault")[0].URL, "botAppId=102") {
		t.Fatalf("设置默认机器人未传 botAppId")
	}

	if err := qq.Add(ctx, &QQBotSaveRequest{QQName: "自有机器人私聊", QQCode: "my-bot-self", SendType: SendTypeQQSelf, BotAppID: "102"}); err != nil {
		t.Fatalf("Add 失败: %v", err)
	}
	var addBody map[string]any
	if err := json.Unmarshal([]byte(mock.requestsTo("/api/open/qqBot/add")[0].Body), &addBody); err != nil {
		t.Fatalf("解析新增请求体失败: %v", err)
	}
	if addBody["sendType"] != float64(SendTypeQQSelf) || addBody["botAppId"] != "102" {
		t.Fatalf("发给自己配置请求体不正确: %v", addBody)
	}

	if err := qq.DeleteCustomBot(ctx, "102"); err != nil {
		t.Fatalf("DeleteCustomBot 失败: %v", err)
	}
	del := mock.requestsTo("customBot/delete")[0]
	if del.Method != "DELETE" || !strings.Contains(del.URL, "?botAppId=102") {
		t.Fatalf("删除自有机器人请求不正确: %s %s", del.Method, del.URL)
	}
}

func TestSettingReceiveLimitParamName(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	client := newTestClient(mock)

	if err := client.Setting().ChangeReceiveLimit(context.Background(), 1); err != nil {
		t.Fatalf("ChangeReceiveLimit 失败: %v", err)
	}
	reqs := mock.requestsTo("changeRecevieLimit")
	if len(reqs) != 1 || !strings.Contains(reqs[0].URL, "recevieLimit=1") {
		t.Fatalf("query 参数名应保持官方拼写 recevieLimit: %+v", reqs)
	}
}

func TestSettingGetUserSettingsAndShowIP(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("getUserSettings", 200,
		`{"code":200,"msg":"ok","data":{"defaultChannel":"wechat","recevieLimit":1,"isSend":1,"showIp":0,"extension":3}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	s, err := client.Setting().GetUserSettings(ctx)
	if err != nil {
		t.Fatalf("GetUserSettings 失败: %v", err)
	}
	if s.DefaultChannel != "wechat" || s.RecevieLimit != 1 || s.IsSend != 1 || s.Extension != 3 {
		t.Fatalf("功能设置解析错误: %+v", s)
	}
	if err := client.Setting().ChangeShowIP(ctx, 1); err != nil {
		t.Fatalf("ChangeShowIP 失败: %v", err)
	}
	reqs := mock.requestsTo("setting/showIp")
	if len(reqs) != 1 || reqs[0].Method != "GET" || !strings.Contains(reqs[0].URL, "showIp=1") {
		t.Fatalf("ChangeShowIP 请求不正确: %+v", reqs)
	}
}

func TestFormCreateSavePublish(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/push/api/open/form/create", 200,
		`{"code":200,"msg":"ok","data":{"id":10001,"title":"用户满意度调查","status":0}}`)
	mock.enqueue("/push/api/open/form/save", 200, `{"code":200,"msg":"ok"}`)
	mock.enqueue("/push/api/open/form/publish", 200,
		`{"code":200,"msg":"ok","data":{"id":10001,"formCode":"a1b2c3d4","status":1}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	created, err := client.Form().Create(ctx, "用户满意度调查")
	if err != nil {
		t.Fatalf("Create 失败: %v", err)
	}
	if created.ID != 10001 {
		t.Fatalf("期望 id=10001，实际 %d", created.ID)
	}
	err = client.Form().Save(ctx, &FormSaveRequest{
		ID:    10001,
		Title: "用户满意度调查",
		Items: []map[string]any{{"id": "q1", "type": "input", "label": "姓名"}},
	})
	if err != nil {
		t.Fatalf("Save 失败: %v", err)
	}
	published, err := client.Form().Publish(ctx, 10001)
	if err != nil {
		t.Fatalf("Publish 失败: %v", err)
	}
	if published.FormCode != "a1b2c3d4" {
		t.Fatalf("formCode 错误: %s", published.FormCode)
	}
	reqs := mock.requestsTo("/push/api/open/form/publish")
	if len(reqs) != 1 || !strings.Contains(reqs[0].URL, "id=10001") {
		t.Fatalf("publish 应带 query id: %+v", reqs)
	}
}

func TestExcelWriteCellsAndSaveObject(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/push/api/open/excel/writeCells", 200,
		`{"code":200,"msg":"ok","data":{"docCode":"Sh3xY7kP","publishDirty":true}}`)
	mock.enqueue("/push/api/open/excel/saveContent", 200,
		`{"code":200,"msg":"ok","data":{"docCode":"Sh3xY7kP","publishDirty":true}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	_, err := client.Excel().WriteCells(ctx, "Sh3xY7kP", "A2", [][]any{{"2026-08-13", 12800}}, "Sheet1")
	if err != nil {
		t.Fatalf("WriteCells 失败: %v", err)
	}
	_, err = client.Excel().SaveContent(ctx, "Sh3xY7kP", map[string]any{"sheetOrder": []string{"sheet-1"}})
	if err != nil {
		t.Fatalf("SaveContent 失败: %v", err)
	}

	writeReqs := mock.requestsTo("/push/api/open/excel/writeCells")
	var writeBody map[string]any
	if err := json.Unmarshal([]byte(writeReqs[0].Body), &writeBody); err != nil {
		t.Fatalf("write body 不是 JSON: %v", err)
	}
	if writeBody["range"] != "A2" || writeBody["sheetName"] != "Sheet1" {
		t.Fatalf("writeCells 参数错误: %s", writeReqs[0].Body)
	}

	saveReqs := mock.requestsTo("/push/api/open/excel/saveContent")
	var saveBody map[string]any
	if err := json.Unmarshal([]byte(saveReqs[0].Body), &saveBody); err != nil {
		t.Fatalf("save body 不是 JSON: %v", err)
	}
	content, ok := saveBody["content"].(string)
	if !ok || !strings.Contains(content, "sheet-1") {
		t.Fatalf("content 应为 JSON 字符串: %s", saveReqs[0].Body)
	}
}

func TestFriendAndTopicUserBlacklist(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/friend/addBlacklist", 200, `{"code":200,"msg":"ok"}`)
	mock.enqueue("/api/open/friend/blacklistList", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"pageSize":20,"total":1,"pages":1,"list":[{"id":4,"friendId":1322,"appId":"wx-own","appName":"自有服务号","nickName":"昵称"}]}}`)
	mock.enqueue("/api/open/friend/removeBlacklist", 200, `{"code":200,"msg":"ok"}`)
	mock.enqueue("/api/open/topicUser/addBlacklist", 200, `{"code":200,"msg":"ok"}`)
	mock.enqueue("/api/open/topicUser/blacklistList", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"list":[{"id":1,"userId":1322}]}}`)
	mock.enqueue("/api/open/topicUser/removeBlacklist", 200, `{"code":200,"msg":"ok"}`)
	client := newTestClient(mock)
	ctx := context.Background()

	if err := client.Friend().AddBlacklist(ctx, 1322); err != nil {
		t.Fatalf("AddBlacklist 失败: %v", err)
	}
	if err := client.Friend().AddBlacklistByApp(ctx, 1322, "wx-own"); err != nil {
		t.Fatalf("AddBlacklistByApp 失败: %v", err)
	}
	if err := client.Friend().AddBlacklistByApp(ctx, 1322, ""); err != nil {
		t.Fatalf("AddBlacklistByApp 空 appId 失败: %v", err)
	}
	page, err := client.Friend().BlacklistList(ctx, NewPageQuery(1, 20))
	if err != nil {
		t.Fatalf("BlacklistList 失败: %v", err)
	}
	if page.List[0].FriendID != 1322 || page.List[0].AppID != "wx-own" || page.List[0].AppName != "自有服务号" {
		t.Fatalf("黑名单项错误: %+v", page.List[0])
	}
	if err := client.Friend().RemoveBlacklist(ctx, 4); err != nil {
		t.Fatalf("RemoveBlacklist 失败: %v", err)
	}
	if err := client.TopicUser().AddBlacklist(ctx, 10); err != nil {
		t.Fatalf("topic AddBlacklist 失败: %v", err)
	}
	users, err := client.TopicUser().BlacklistList(ctx, NewTopicUserListQuery(1, 20, 100))
	if err != nil {
		t.Fatalf("topic BlacklistList 失败: %v", err)
	}
	if users.List[0].ID != 1 {
		t.Fatalf("id 错误: %+v", users.List[0])
	}
	if err := client.TopicUser().RemoveBlacklist(ctx, 1); err != nil {
		t.Fatalf("topic RemoveBlacklist 失败: %v", err)
	}
	reqs := mock.requestsTo("/api/open/friend/addBlacklist")
	if len(reqs) != 3 ||
		!strings.HasSuffix(reqs[0].URL, "?friendId=1322") ||
		!strings.HasSuffix(reqs[1].URL, "?friendId=1322&appId=wx-own") ||
		!strings.HasSuffix(reqs[2].URL, "?friendId=1322&appId=") {
		t.Fatalf("friend addBlacklist query 错误: %+v", reqs)
	}
	topicList := mock.requestsTo("/api/open/topicUser/blacklistList")
	var body map[string]any
	if err := json.Unmarshal([]byte(topicList[0].Body), &body); err != nil {
		t.Fatalf("body 不是 JSON: %v", err)
	}
	params := body["params"].(map[string]any)
	if params["topicId"] != float64(100) {
		t.Fatalf("topicId 错误: %v", params["topicId"])
	}
}

func TestFormListUsesCurrentAndParams(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/push/api/open/form/list", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"pageSize":20,"total":0,"pages":0,"list":[]}}`)
	client := newTestClient(mock)
	status := 1
	_, err := client.Form().List(context.Background(), NewFormListQueryFilter(1, 20, "满意度", &status))
	if err != nil {
		t.Fatalf("Form List 失败: %v", err)
	}
	reqs := mock.requestsTo("/push/api/open/form/list")
	var body map[string]any
	if err := json.Unmarshal([]byte(reqs[0].Body), &body); err != nil {
		t.Fatalf("body 不是 JSON: %v", err)
	}
	if body["current"] != float64(1) {
		t.Fatalf("current 错误: %v", body["current"])
	}
	params := body["params"].(map[string]any)
	if params["keyword"] != "满意度" || params["status"] != float64(1) {
		t.Fatalf("params 错误: %v", params)
	}
}

func TestDocImport(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/push/api/open/doc/import", 200,
		`{"code":200,"msg":"ok","data":{"docCode":"Ab3xY7kP","title":"本周工作同步"}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	imported, err := client.Doc().ImportWord(ctx, []byte("hello"), "本周工作同步.docx")
	if err != nil {
		t.Fatalf("ImportWord 失败: %v", err)
	}
	if imported.DocCode != "Ab3xY7kP" {
		t.Fatalf("docCode 错误: %s", imported.DocCode)
	}
	reqs := mock.requestsTo("/push/api/open/doc/import")
	if len(reqs) != 1 || !reqs[0].Raw {
		t.Fatalf("import 应走 ExecuteRaw: %+v", reqs)
	}
	if !strings.Contains(reqs[0].Headers["Content-Type"], "multipart/form-data; boundary=") {
		t.Fatalf("Content-Type 错误: %s", reqs[0].Headers["Content-Type"])
	}
}

func TestForwardRuleAndLog(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/forwardRule/list", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"list":[{"id":1,"ruleName":"阿里云监控多渠道","sourceType":1}]}}`)
	mock.enqueue("/api/open/forwardRule/add", 200, `{"code":200,"msg":"ok"}`)
	mock.enqueue("/api/open/forwardRule/test", 200,
		`{"code":200,"msg":"ok","data":{"matched":true,"title":"ECS-内存使用率","conditionExpr":"alertState == 'ALERT'"}}`)
	mock.enqueue("/api/open/forwardRule/setting?mode=1", 200, `{"code":200,"msg":"ok"}`)
	mock.enqueue("/api/open/forwardRule/setting", 200, `{"code":200,"msg":"ok","data":{"mode":1}}`)
	mock.enqueue("/api/open/forwardLog/list", 200,
		`{"code":200,"msg":"ok","data":{"pageNum":1,"list":[{"id":9,"ruleId":1,"matchResult":1}]}}`)
	mock.enqueue("/api/open/forwardLog/detail", 200,
		`{"code":200,"msg":"ok","data":{"id":9,"ruleId":1,"requestBody":"{\"alertState\":\"ALERT\"}"}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	page, err := client.ForwardRule().List(ctx, NewPageQuery(1, 20))
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	if page.List[0].RuleName != "阿里云监控多渠道" {
		t.Fatalf("规则名错误: %+v", page.List[0])
	}

	tokenID := int64(-1)
	sourceType := 1
	if err := client.ForwardRule().Add(ctx, &ForwardRuleSaveRequest{
		RuleName:   "阿里云监控多渠道",
		TokenID:    &tokenID,
		SourceType: &sourceType,
		Variables:  []ForwardVariable{{VarName: "alertState", SourceType: 3, ExtractType: 1, ExtractKey: "alertState"}},
	}); err != nil {
		t.Fatalf("Add 失败: %v", err)
	}
	tested, err := client.ForwardRule().Test(ctx, &ForwardRuleTestRequest{
		SourceType:    &sourceType,
		Body:          `{"alertState":"ALERT"}`,
		ConditionExpr: "alertState == 'ALERT'",
	})
	if err != nil {
		t.Fatalf("Test 失败: %v", err)
	}
	if !tested.Matched {
		t.Fatalf("期望命中: %+v", tested)
	}
	setting, err := client.ForwardRule().GetSetting(ctx)
	if err != nil {
		t.Fatalf("GetSetting 失败: %v", err)
	}
	if setting.Mode != 1 {
		t.Fatalf("mode 错误: %+v", setting)
	}
	if err := client.ForwardRule().SaveSetting(ctx, int(ForwardModeOnFallback)); err != nil {
		t.Fatalf("SaveSetting 失败: %v", err)
	}

	matchResult := 1
	ruleID := int64(1)
	logs, err := client.ForwardLog().List(ctx, NewForwardLogListQueryFilter(1, 20, &ruleID, &matchResult))
	if err != nil {
		t.Fatalf("Log List 失败: %v", err)
	}
	if logs.List[0].ID != 9 {
		t.Fatalf("log id 错误: %+v", logs.List[0])
	}
	detail, err := client.ForwardLog().Detail(ctx, 9)
	if err != nil {
		t.Fatalf("Log Detail 失败: %v", err)
	}
	if !strings.Contains(detail.RequestBody, "ALERT") {
		t.Fatalf("requestBody 错误: %+v", detail)
	}

	addReqs := mock.requestsTo("/api/open/forwardRule/add")
	var addBody map[string]any
	if err := json.Unmarshal([]byte(addReqs[0].Body), &addBody); err != nil {
		t.Fatalf("add body 不是 JSON: %v", err)
	}
	if addBody["tokenId"] != float64(-1) {
		t.Fatalf("tokenId 应发送 -1: %v", addBody["tokenId"])
	}
	if len(mock.requestsTo("setting?mode=1")) == 0 {
		t.Fatal("SaveSetting 应带 mode=1")
	}
	logList := mock.requestsTo("/api/open/forwardLog/list")
	var listBody map[string]any
	if err := json.Unmarshal([]byte(logList[0].Body), &listBody); err != nil {
		t.Fatalf("log list body 不是 JSON: %v", err)
	}
	params := listBody["params"].(map[string]any)
	if params["matchResult"] != float64(1) {
		t.Fatalf("matchResult 错误: %v", params)
	}
	if !strings.Contains(mock.requestsTo("/api/open/forwardLog/detail")[0].URL, "logId=9") {
		t.Fatalf("detail 应带 logId: %s", mock.requestsTo("/api/open/forwardLog/detail")[0].URL)
	}
}

func TestExcelImport(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/push/api/open/excel/import", 200,
		`{"code":200,"msg":"ok","data":{"docCode":"Sh3xY7kP","title":"销售日报"}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	imported, err := client.Excel().ImportExcel(ctx, []byte("xlsx"), "销售日报.xlsx")
	if err != nil {
		t.Fatalf("ImportExcel 失败: %v", err)
	}
	if imported.DocCode != "Sh3xY7kP" {
		t.Fatalf("docCode 错误: %s", imported.DocCode)
	}
}

func TestTopicEditAndSetOpenUseTopicID(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	client := newTestClient(mock)

	if _, err := client.Topic().Edit(context.Background(), &TopicEditRequest{TopicID: 7, TopicCode: "c", TopicName: "n"}); err != nil {
		t.Fatalf("Edit 失败: %v", err)
	}
	if _, err := client.Topic().SetOpen(context.Background(), 7, 1); err != nil {
		t.Fatalf("SetOpen 失败: %v", err)
	}
	var edit, isOpen map[string]any
	_ = json.Unmarshal([]byte(mock.requestsTo("/api/open/topic/editTopic")[0].Body), &edit)
	_ = json.Unmarshal([]byte(mock.requestsTo("/api/open/topic/isOpen")[0].Body), &isOpen)
	if edit["topicId"] != float64(7) || edit["topic"] != nil {
		t.Fatalf("editTopic 应传 topicId: %v", edit)
	}
	if isOpen["topicId"] != float64(7) || isOpen["topic"] != nil || isOpen["isOpen"] != float64(1) {
		t.Fatalf("isOpen 应传 topicId: %v", isOpen)
	}
}

func TestWebhookTypeBarkIs5(t *testing.T) {
	if WebhookTypeBark != 5 {
		t.Fatalf("bark 的 webhookType 应为 5，实际 %d", WebhookTypeBark)
	}
}

func TestNewOpenEndpoints(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/mp/detail", 200, `{"code":200,"msg":"ok","data":{"id":3,"nickName":"pp","qrcodeUrl":"q"}}`)
	client := newTestClient(mock)
	ctx := context.Background()

	if _, err := client.Webhook().Delete(ctx, 9); err != nil {
		t.Fatalf("Webhook Delete 失败: %v", err)
	}
	mp, err := client.Channel().MpDetail(ctx, 3)
	if err != nil {
		t.Fatalf("MpDetail 失败: %v", err)
	}
	if mp.ID != 3 || mp.NickName != "pp" || mp.QrcodeURL != "q" {
		t.Fatalf("MpDetail 解析错误: %+v", mp)
	}
	if err := client.Friend().Delete(ctx, 5); err != nil {
		t.Fatalf("Friend Delete 失败: %v", err)
	}
	if err := client.Friend().DeleteByApp(ctx, 5, "wxapp"); err != nil {
		t.Fatalf("Friend DeleteByApp 失败: %v", err)
	}

	want := []string{
		"GET /api/open/webhook/delete?webhookId=9",
		"GET /api/open/mp/detail?id=3",
		"GET /api/open/friend/deleteFriend?friendId=5",
		"GET /api/open/friend/deleteFriend?friendId=5&appId=wxapp",
	}
	var got []string
	for _, r := range mock.Requests {
		if strings.Contains(r.URL, "getAccessKey") {
			continue
		}
		path := r.URL[strings.Index(r.URL, "/api/"):]
		got = append(got, r.Method+" "+path)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("请求不符合预期:\n%s", strings.Join(got, "\n"))
	}
}

func TestSendCountAllFields(t *testing.T) {
	mock := newMockHTTPRequester()
	mock.enqueue("getAccessKey", 200, accessKeyResponse)
	mock.enqueue("/api/open/user/sendCount", 200, `{"code":200,"msg":"ok","data":{"wechatSendCount":1,"smsSendCount":2,"clawBotSendCount":3,"cmccSendCount":4}}`)
	client := newTestClient(mock)

	c, err := client.User().GetSendCount(context.Background())
	if err != nil {
		t.Fatalf("SendCount 失败: %v", err)
	}
	if c.WechatSendCount != 1 || c.SmsSendCount != 2 || c.ClawBotSendCount != 3 || c.CmccSendCount != 4 {
		t.Fatalf("SendCount 解析错误: %+v", c)
	}
}
