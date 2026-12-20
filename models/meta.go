// MDD (Metadata-Driven Development) bindings for meta.yaml.
// modelgen updates declarations marked with mdd:generated.
// https://github.com/metadata-driven/mdd

package models

import (
	_ "embed"

	"github.com/metadata-driven/mdd/meta"
)

//go:embed meta.yaml
var mddMetaYAML []byte // mdd:generated

var Meta = meta.MustParseYAML(mddMetaYAML).Bind(&Models, &Enums, &Domains, &Sources) // mdd:generated

var Models struct {
	User struct {
		meta.Model
		Login        meta.Attribute
		Name         meta.Attribute
		Created      meta.Attribute
		Type         meta.Attribute
		PasswordHash meta.Attribute
		Active       meta.Attribute
		Language     meta.Attribute
		Country      meta.Attribute
		Address      meta.Attribute
		Bio          meta.Attribute
		Ava          meta.Attribute
		ID           meta.Attribute
	}
	Country struct {
		meta.Model
		Code  meta.Attribute
		Title meta.Attribute
		Icon  meta.Attribute
		ID    meta.Attribute
	}
} // mdd:generated

var Enums struct {
	User struct {
		Type struct {
			meta.Enum
			User  meta.EnumItem
			Admin meta.EnumItem
		}
		Language struct {
			meta.Enum
			En meta.EnumItem
			Ru meta.EnumItem
			Zh meta.EnumItem
			Ja meta.EnumItem
			Es meta.EnumItem
			Fr meta.EnumItem
			De meta.EnumItem
		}
	}
} // mdd:generated

var Domains struct{} // mdd:generated

var Sources struct {
	Main  meta.Source
	Files meta.Source
	Mem   meta.Source
} // mdd:generated
