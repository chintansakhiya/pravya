package services

// The messages of these errors are written for the manager and are safe to show.

// InputError means the request itself is wrong
type InputError string

func (e InputError) Error() string { return string(e) }

// RuleError means the request is fine but the current records don't allow it
type RuleError string

func (e RuleError) Error() string { return string(e) }
