package commands

import "context"

func newCommand() Definition {
	return Definition{
		Name:        "new",
		Description: "Start a new conversation (preserves old session)",
		Usage:       "/new",
		Handler: func(_ context.Context, req Request, rt *Runtime) error {
			if rt == nil || rt.NewSession == nil {
				return req.Reply(unavailableMsg)
			}
			newKey, err := rt.NewSession()
			if err != nil {
				return req.Reply("Failed to create new session: " + err.Error())
			}
			_ = newKey
			return req.Reply("New conversation started!")
		},
	}
}
