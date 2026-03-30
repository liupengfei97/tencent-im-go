package main

import (
	"context"
	"fmt"
	"log"

	"github.com/liupengfei97/tencent-im-go"
	"github.com/liupengfei97/tencent-im-go/account"
	"github.com/liupengfei97/tencent-im-go/group"
	"github.com/liupengfei97/tencent-im-go/message"
	"github.com/liupengfei97/tencent-im-go/mute"
	"github.com/liupengfei97/tencent-im-go/profile"
	"github.com/liupengfei97/tencent-im-go/sns"
)

func main() {
	// 创建配置
	config := im.NewConfig(1400000000, "admin", "your-secret-key", im.RegionChina)

	// 创建客户端
	client, err := im.New(config)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// ===== 账号管理示例 =====

	// 导入账号
	accountResp, err := client.Account().Import(ctx, &account.ImportRequest{
		UserID: "test_user",
		Nick:   "Test User",
	})
	if err != nil {
		log.Printf("Import failed: %v", err)
	} else {
		fmt.Printf("Import success: %+v\n", accountResp)
	}

	// 查询账号在线状态
	onlineResp, err := client.Account().QueryOnlineStatus(ctx, &account.QueryOnlineStatusRequest{
		ToAccounts: []string{"test_user"},
	})
	if err != nil {
		log.Printf("Query online status failed: %v", err)
	} else {
		fmt.Printf("Online status: %+v\n", onlineResp)
	}

	// ===== 单聊消息示例 =====

	// 发送单聊消息
	msgResp, err := client.Message().SendC2C(ctx, &message.SendC2CRequest{
		FromAccount: "admin",
		ToAccount:   "test_user",
		MsgRandom:   12345,
		MsgBody: []message.MsgBody{
			{
				MsgType:    "TIMTextElem",
				MsgContent: message.MsgContent{Text: "Hello, World!"},
			},
		},
	})
	if err != nil {
		log.Printf("Send message failed: %v", err)
	} else {
		fmt.Printf("Send message success: %+v\n", msgResp)
	}

	// ===== 资料管理示例 =====

	// 设置资料
	_, err = client.Profile().SetPortrait(ctx, &profile.SetPortraitRequest{
		FromAccount: "admin",
		Profiles: []profile.ProfileItem{
			{
				Nick:    "Test Admin",
				Gender:  1,
				FaceURL: "https://example.com/avatar.jpg",
			},
		},
	})
	if err != nil {
		log.Printf("Set portrait failed: %v", err)
	}

	// 拉取资料
	portraitResp, err := client.Profile().GetPortrait(ctx, &profile.GetPortraitRequest{
		FromAccount: "admin",
		ToAccounts:  []string{"test_user"},
		TagList:     []string{"Tag_Profile_IM_Nick"},
	})
	if err != nil {
		log.Printf("Get portrait failed: %v", err)
	} else {
		fmt.Printf("Portrait: %+v\n", portraitResp)
	}

	// ===== 关系链管理示例 =====

	// 添加好友
	addFriendResp, err := client.SNS().AddFriend(ctx, &sns.AddFriendRequest{
		FromAccount: "admin",
		Friends: []sns.FriendItem{
			{
				ToAccount: "test_user",
				Remark:    "My Friend",
			},
		},
	})
	if err != nil {
		log.Printf("Add friend failed: %v", err)
	} else {
		fmt.Printf("Add friend result: %+v\n", addFriendResp)
	}

	// 拉取好友列表
	getFriendsResp, err := client.SNS().GetFriends(ctx, &sns.GetFriendsRequest{
		FromAccount: "admin",
		StartIndex:  0,
	})
	if err != nil {
		log.Printf("Get friends failed: %v", err)
	} else {
		fmt.Printf("Friends: %+v\n", getFriendsResp)
	}

	// ===== 群组管理示例 =====

	// 创建群组
	createGroupResp, err := client.Group().CreateGroup(ctx, &group.CreateGroupRequest{
		Owner_Account: "admin",
		Type:          "Public",
		Name:          "Test Group",
		Introduction:  "This is a test group",
	})
	if err != nil {
		log.Printf("Create group failed: %v", err)
	} else {
		fmt.Printf("Group created: %+v\n", createGroupResp)
	}

	// 发送群消息
	sendGroupMsgResp, err := client.Group().SendGroupMessage(ctx, &group.SendGroupMessageRequest{
		GroupID:        createGroupResp.GroupID,
		Sender_Account: "admin",
		MsgRandom:      54321,
		MsgBody: []group.MsgBody{
			{
				MsgType:    "TIMTextElem",
				MsgContent: group.MsgContent{Text: "Hello, Group!"},
			},
		},
	})
	if err != nil {
		log.Printf("Send group message failed: %v", err)
	} else {
		fmt.Printf("Send group message success: %+v\n", sendGroupMsgResp)
	}

	// ===== 全局禁言示例 =====

	// 设置全局禁言
	_, err = client.Mute().SetNoSpeaking(ctx, &mute.SetNoSpeakingRequest{
		Account:         "test_user",
		C2CNoSpeaking:   1,
		GroupNoSpeaking: 1,
	})
	if err != nil {
		log.Printf("Set no speaking failed: %v", err)
	}

	// 查询全局禁言
	noSpeakingResp, err := client.Mute().GetNoSpeaking(ctx, &mute.GetNoSpeakingRequest{
		Account: "test_user",
	})
	if err != nil {
		log.Printf("Get no speaking failed: %v", err)
	} else {
		fmt.Printf("No speaking setting: %+v\n", noSpeakingResp)
	}
}
