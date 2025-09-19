package client

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	zero "github.com/wdvxdr1123/ZeroBot"
)
import "github.com/google/uuid"

const typeUser = uint64(0)
const typeGroup = uint64(1)

func (c lpClientImpl) UserID(user int64) *uuid.UUID {
	var u uuid.UUID
	binary.BigEndian.PutUint64(u[:8], uint64(user))
	binary.BigEndian.PutUint64(u[8:], typeUser)
	return &u
}

type createUserReq struct {
	UniqueId string `json:"uniqueId"`
	Username string `json:"username"`
}

func (c lpClientImpl) UserNew(user *zero.User) error {
	return c.UserNewEx(user.NickName, user.ID)
}

func (c lpClientImpl) UserNewEx(name string, uin int64) error {
	request, err := c.request("user")
	if err != nil {
		return err
	}

	marshal, err := json.Marshal(createUserReq{
		UniqueId: c.UserID(uin).String(),
		Username: name,
	})
	if err != nil {
		return err
	}
	request.Body = io.NopCloser(bytes.NewReader(marshal))
	request.Method = http.MethodPost

	resp, err := c.client.Do(request)
	if err != nil {
		return err
	}

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return c.formatHttpError(resp)
	}

	return nil
}

type UserLookupResp struct {
	Username string `json:"username"`
	UniqueId string `json:"uniqueId"`
}

func (c lpClientImpl) userLookup0(request *http.Request) (*UserLookupResp, error) {
	do, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}

	if do.StatusCode == 200 {
		all, err := io.ReadAll(do.Body)
		if err != nil {
			return nil, err
		}

		var resp UserLookupResp
		err = json.Unmarshal(all, &resp)
		return &resp, err
	} else if do.StatusCode == 404 {
		return nil, nil
	}
	return nil, c.formatHttpError(do)
}

func (c lpClientImpl) UserLookupByName(username string) (*UserLookupResp, error) {
	request, err := c.request("user/lookup")
	if err != nil {
		return nil, err
	}

	query := request.URL.Query()
	query.Set("username", username)
	request.URL.RawQuery = query.Encode()
	return c.userLookup0(request)
}

func (c lpClientImpl) UserLookupByUin(uin int64) (*UserLookupResp, error) {
	request, err := c.request("user/lookup")
	if err != nil {
		return nil, err
	}

	query := request.URL.Query()
	query.Set("uniqueId", c.UserID(uin).String())
	request.URL.RawQuery = query.Encode()
	return c.userLookup0(request)
}

type userNodeAddReq struct {
	Key     string       `json:"key"`
	Value   bool         `json:"value"`
	Context *[]LPContext `json:"context,omitempty"`
}

func (c lpClientImpl) UserNodeAdd(uin int64, key string, value bool, context *[]LPContext) (int, error) {
	request, err := c.request(fmt.Sprintf("user/%s/nodes", c.UserID(uin).String()))
	if err != nil {
		return -1, err
	}
	marshal, err := json.Marshal(userNodeAddReq{
		Key:     key,
		Value:   value,
		Context: context,
	})
	if err != nil {
		return -1, err
	}
	request.Body = io.NopCloser(bytes.NewReader(marshal))
	do, err := c.client.Do(request)
	if err != nil {
		return -1, err
	}
	return do.StatusCode, err
}

func (c lpClientImpl) UserNodeSet(uin int64, key string, value bool, context *[]LPContext) (int, error) {
	request, err := c.request(fmt.Sprintf("user/%s/nodes", c.UserID(uin).String()))
	if err != nil {
		return -1, err
	}
	marshal, err := json.Marshal(userNodeAddReq{
		Key:     key,
		Value:   value,
		Context: context,
	})
	if err != nil {
		return -1, err
	}
	request.Method = http.MethodPut
	request.Body = io.NopCloser(bytes.NewReader(marshal))
	do, err := c.client.Do(request)
	if err != nil {
		return -1, err
	}
	return do.StatusCode, err
}

func (c lpClientImpl) UserPermissionSetGlobal(uin int64, key string, value bool) error {
	add, err := c.UserNodeSet(uin, key, value, nil)
	if err != nil {
		return err
	}
	if add != 200 {
		return errors.New(fmt.Sprintf("remote responded %d", add))
	}
	return nil
}

func (c lpClientImpl) UserPermissionSetGroupContextual(ctx *zero.Ctx, key string, value bool) error {
	evt := ctx.Event
	set, err := c.UserNodeSet(
		evt.UserID,
		key,
		value,
		&[]LPContext{
			*NewGroupContext(evt),
		},
	)

	if err != nil {
		return err
	}
	if set != 200 {
		return errors.New(fmt.Sprintf("remote responded %d", set))
	}
	return nil
}

type userPermissionCheckResp struct {
	Result string `json:"result"`
}

func (c lpClientImpl) userPermissionCheck0(request *http.Request) (bool, error) {
	do, err := c.client.Do(request)
	if err != nil || do.StatusCode != 200 {
		return false, err
	}

	all, err := io.ReadAll(do.Body)
	if err != nil {
		return false, err
	}
	var resp userPermissionCheckResp
	if err = json.Unmarshal(all, &resp); err != nil {
		return false, err
	}

	return resp.Result == "true", nil
}

func (c lpClientImpl) UserPermissionCheck(uin int64, key string) (bool, error) {
	request, err := c.request(fmt.Sprintf("user/%s/permission-check", c.UserID(uin).String()))
	if err != nil {
		return false, err
	}
	query := request.URL.Query()
	query.Set("permission", key)
	request.URL.RawQuery = query.Encode()
	return c.userPermissionCheck0(request)
}

type userPermissionCheckReq struct {
	Permission   string
	QueryOptions userPermissionCheckQueryOptions `json:"queryOptions"`
}

type userPermissionCheckQueryOptions struct {
	Contexts *[]LPContext `json:"contexts,omitempty"`
}

func (c lpClientImpl) UserPermissionCheckGroupContextual(ctx *zero.Ctx, key string) (bool, error) {
	request, err := c.request(fmt.Sprintf("user/%s/permission-check", c.UserID(ctx.Event.UserID).String()))
	if err != nil {
		return false, err
	}

	req := userPermissionCheckReq{
		Permission: key,
		QueryOptions: userPermissionCheckQueryOptions{
			Contexts: &[]LPContext{
				*NewGroupContext(ctx.Event),
			},
		},
	}
	marshal, err := json.Marshal(req)
	if err != nil {
		return false, err
	}
	request.Body = io.NopCloser(bytes.NewReader(marshal))
	request.Method = http.MethodPost

	return c.userPermissionCheck0(request)
}
