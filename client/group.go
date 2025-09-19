package client

func (c lpClientImpl) GroupContainsUser(uin int64, group string) (bool, error) {
	return c.UserPermissionCheck(uin, "group."+group)
}
