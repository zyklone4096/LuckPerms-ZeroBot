package LuckPerms_ZeroBot

import (
	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/zyklone4096/LuckPerms-ZeroBot/client"
)

func EnsureUserExists(c *client.LuckPermsClient, ctx *zero.Ctx) error {
	resp, err := (*c).UserLookupByUin(ctx.Event.UserID)
	if err != nil {
		return err
	}
	if resp == nil || resp.Username != ctx.Event.Sender.NickName { // not exists or name changed
		return (*c).UserNew(ctx.Event.Sender)
	}
	return nil
}

func CheckPermissionThen(c *client.LuckPermsClient, permission string, handler func(ctx *zero.Ctx)) func(*zero.Ctx) {
	return func(ctx *zero.Ctx) {
		if check, _ := (*c).UserPermissionCheck(ctx.Event.UserID, permission); check {
			handler(ctx)
		}
	}
}

func CheckGroupContextualPermissionThen(c *client.LuckPermsClient, permission string, handler func(ctx *zero.Ctx)) func(*zero.Ctx) {
	return func(ctx *zero.Ctx) {
		if check, _ := (*c).UserPermissionCheckGroupContextual(ctx, permission); check {
			handler(ctx)
		}
	}
}
