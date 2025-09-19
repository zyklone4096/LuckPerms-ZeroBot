package client

import (
	"strconv"

	zero "github.com/wdvxdr1123/ZeroBot"
)

func NewGroupContext(evt *zero.Event) *LPContext {
	context := LPContext{
		Key:   "group",
		Value: strconv.FormatInt(evt.GroupID, 10),
	}
	return &context
}
