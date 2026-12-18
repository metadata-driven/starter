package models

import (
	"github.com/metadata-driven/mdd"
)

type App struct{ mdd.Application[Context] } // mdd:generated

func NewApp() (*App, error) { return mdd.NewApp[App](Meta) } // mdd:generated
