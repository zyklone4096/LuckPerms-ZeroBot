package client

import (
	"net/http"

	"github.com/google/uuid"
	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/zyklone4096/LuckPerms-ZeroBot/misc"
)

type LuckPermsClient interface {
	UserID(user int64) *uuid.UUID

	UserNew(user *zero.User) error
	UserNewEx(name string, uin int64) error
	UserLookupByName(username string) (*UserLookupResp, error)
	UserLookupByUin(uin int64) (*UserLookupResp, error)
	UserNodeAdd(uin int64, key string, value bool, context *[]LPContext) (int, error)
	UserNodeSet(uin int64, key string, value bool, context *[]LPContext) (int, error)
	UserPermissionSetGlobal(uin int64, key string, value bool) error
	UserPermissionSetGroupContextual(ctx *zero.Ctx, key string, value bool) error
	UserPermissionCheck(uin int64, key string) (bool, error)
	UserPermissionCheckGroupContextual(ctx *zero.Ctx, key string) (bool, error)

	GroupContainsUser(uin int64, group string) (bool, error)

	Ping() (*misc.HealthResponse, error)
}

type LPContext struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func NewClient(Host string, Auth *string) *LuckPermsClient {
	var client LuckPermsClient
	client = lpClientImpl{
		Host, Auth,

		http.Client{},
	}
	return &client
}
