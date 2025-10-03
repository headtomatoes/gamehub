package user

import "net"

type User struct {
	Name string `json:"username"`
	//ID       string   `json:"userid"`
	//Password string   `json:"password"` // hash pass
	Conn net.Conn `json:"-"`
}
