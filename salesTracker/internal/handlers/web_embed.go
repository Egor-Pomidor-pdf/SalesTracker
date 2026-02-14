package handler

import (
	"embed"
	"io/fs"
)


//go:embed static/*
var embeddedStatic embed.FS

var assetsFS fs.FS

func init() {
	sub, err := fs.Sub(embeddedStatic, "static")
	if err != nil {
		panic(err)
	}
	assetsFS = sub
}