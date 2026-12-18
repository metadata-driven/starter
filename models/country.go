package models

import (
	"github.com/metadata-driven/mdd"
)

type Country struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[Country](Meta, "country") // mdd:generated

func (ctx *Context) Countries() *mdd.Set[Country] { return mdd.NewSet[Country](ctx) } // mdd:generated

func (c *Country) Context() *Context { return mdd.Ctx[Context](c) }          // mdd:generated
func (c *Country) ID() uint64        { return mdd.ID(c) }                    // mdd:generated
func (c *Country) Code() string      { return mdd.Attr[string](c, "code") }  // mdd:generated
func (c *Country) Title() string     { return mdd.Attr[string](c, "title") } // mdd:generated
func (c *Country) Icon() string      { return mdd.Attr[string](c, "icon") }  // mdd:generated

func (c *Country) SetCode(v string) *Country  { return mdd.SetAttr(c, "code", v) }  // mdd:generated
func (c *Country) SetTitle(v string) *Country { return mdd.SetAttr(c, "title", v) } // mdd:generated
func (c *Country) SetIcon(v string) *Country  { return mdd.SetAttr(c, "icon", v) }  // mdd:generated

// Uncomment any model lifecycle hooks you want to implement.
// func (c *Country) OnNew() {}
// func (c *Country) OnDelete() {}
// func (c *Country) OnCommit() {}
// func (c *Country) OnAfterCommit() {}
