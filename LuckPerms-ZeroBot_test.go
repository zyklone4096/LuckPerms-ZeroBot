package LuckPerms_ZeroBot

import (
	"fmt"
	"testing"

	"github.com/zyklone4096/LuckPerms-ZeroBot/client"
)

func TestUserCreate(t *testing.T) {
	c := *client.NewClient("http://127.0.0.1:8080/", nil)

	println("=== UserNewEx ===")
	err := c.UserNewEx("test", 114514)
	if err != nil {
		panic(err)
	}

	println("=== UserLookupByName ===")
	name, err := c.UserLookupByName("test")
	if err == nil {
		fmt.Printf("By name: %v\n", name)
	} else {
		panic(err)
	}

	println("=== UserLookupByUin ===")
	uin, err := c.UserLookupByUin(114514)
	if err == nil {
		fmt.Printf("By UIN: %v\n", uin)
	} else {
		panic(err)
	}

	println("=== GroupContainsUser ===")
	check, err := c.GroupContainsUser(114514, "testgroup")
	if err == nil {
		println(check)
	} else {
		panic(err)
	}
}
