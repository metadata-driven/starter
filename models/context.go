package models

import (
	"github.com/metadata-driven/mdd"
)

type Context struct{ mdd.Context } // mdd:generated

func (ctx *Context) App() *App { return mdd.App[App](ctx) } // mdd:generated
