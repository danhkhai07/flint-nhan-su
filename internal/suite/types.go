package suite

import (
	"slices"

	"flintsoftware.vn/flint-nhan-su/internal/access"
	"flintsoftware.vn/flint-nhan-su/internal/hr"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/router"
)

// Types are the structs of the API that the web app gets as TypeScript, Unions the texts with a fixed set of values.
var Types = slices.Concat([]any{config.App{}, router.IDReply{}, router.DoneReply{}, router.ErrorReply{}},
	access.Types, hr.Types)
var Unions = slices.Concat([]any{config.AuthModes}, hr.Unions)
