package types

import auth "github.com/autopilot3/ap3-auth-go"

type Session struct {
	auth.Session
	SomeCustomValue string
}
