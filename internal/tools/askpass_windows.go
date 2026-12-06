package tools

// AskpassEnv is nil on Windows: winget asks for elevation itself.
func AskpassEnv() []string { return nil }
