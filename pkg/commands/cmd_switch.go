package commands

import (
	"context"
	"fmt"
)

func switchCommand() Definition {
	return Definition{
		Name:        "switch",
		Description: "Switch model or session",
		SubCommands: []SubCommand{
			{
				Name:        "model",
				Description: "Switch to a different model",
				ArgsUsage:   "to <name>",
				Handler: func(_ context.Context, req Request, rt *Runtime) error {
					if rt == nil || rt.SwitchModel == nil {
						return req.Reply(unavailableMsg)
					}
					// Parse: /switch model to <value>
					value := nthToken(req.Text, 3) // tokens: [/switch, model, to, <value>]
					if nthToken(req.Text, 2) != "to" || value == "" {
						return req.Reply("Usage: /switch model to <name>")
					}
					oldModel, err := rt.SwitchModel(value)
					if err != nil {
						return req.Reply(err.Error())
					}
					return req.Reply(fmt.Sprintf("Switched model from %s to %s", oldModel, value))
				},
			},
			{
				Name:        "channel",
				Description: "Moved to /check channel",
				Handler: func(_ context.Context, req Request, _ *Runtime) error {
					return req.Reply("This command has moved. Please use: /check channel <name>")
				},
			},
			{
				Name:        "session",
				Description: "Switch to a different session",
				ArgsUsage:   "<session_key>",
				Handler: func(_ context.Context, req Request, rt *Runtime) error {
					if rt == nil || rt.SwitchSession == nil {
						return req.Reply(unavailableMsg)
					}
					// Parse: /switch session <key>
					key := nthToken(req.Text, 2) // tokens: [/switch, session, <key>]
					if key == "" {
						return req.Reply("Usage: /switch session <session_key>\nUse /list sessions to see available sessions")
					}
					if err := rt.SwitchSession(key); err != nil {
						return req.Reply("Failed to switch session: " + err.Error())
					}
					return req.Reply(fmt.Sprintf("Switched to session: %s", key))
				},
			},
		},
	}
}
